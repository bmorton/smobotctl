// Package cooklog reads a log of status readings (NDJSON, as written by
// `smobotctl watch --log`) and summarizes the cook.
package cooklog

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/bmorton/smobotctl/internal/smobot"
)

// minRateSpan is the least history a rate of rise is computed from. Less
// than this and probe noise dominates.
const minRateSpan = 5 * time.Minute

// Options tunes a summary.
type Options struct {
	// Window is how far back from the last reading the rate of rise looks.
	Window time.Duration
	// Tolerance is how far the pit may be from the setpoint and still count
	// as in range.
	Tolerance int
	// Food1Target and Food2Target are the temperatures to estimate an
	// arrival time for; nil means no estimate.
	Food1Target, Food2Target *int
}

// Summary describes a cook so far.
type Summary struct {
	Readings        int       `json:"readings"`
	Skipped         int       `json:"skipped_lines"`
	Units           string    `json:"units"`
	Start           time.Time `json:"start"`
	End             time.Time `json:"end"`
	DurationSeconds int       `json:"duration_seconds"`
	Grill           *Pit      `json:"grill"`
	Food1           *Food     `json:"food1"`
	Food2           *Food     `json:"food2"`
	Damper          *Damper   `json:"damper"`
	LidOpenReadings int       `json:"lid_open_readings"`
}

// Pit summarizes the grill probe.
type Pit struct {
	Min  int     `json:"min"`
	Max  int     `json:"max"`
	Avg  float64 `json:"avg"`
	Last int     `json:"last"`
	// Setpoint is the most recent setpoint.
	Setpoint *int `json:"setpoint"`
	// InRangePercent is the share of readings taken while active in which
	// the pit was within Tolerance of the setpoint at the time; nil when
	// there were none.
	InRangePercent *float64 `json:"in_range_percent"`
	Tolerance      int      `json:"tolerance"`
}

// Food summarizes one food probe.
type Food struct {
	First int `json:"first"`
	Last  int `json:"last"`
	Max   int `json:"max"`
	// RatePerHour is the rise over the rate window, in degrees per hour; nil
	// when the window holds too little history.
	RatePerHour *float64 `json:"rate_per_hour"`
	Target      *int     `json:"target"`
	// Reached is whether the probe is at or above Target.
	Reached bool `json:"reached"`
	// ETASeconds and ETA extrapolate the current rate to Target. They are
	// nil without a target, without a rate, or when the temperature is not
	// rising.
	ETASeconds *int       `json:"eta_seconds"`
	ETA        *time.Time `json:"eta"`
}

// Damper summarizes the damper position while it was reported.
type Damper struct {
	Avg  float64 `json:"avg"`
	Last int     `json:"last"`
}

// Read parses NDJSON status readings. Blank lines are ignored; lines that are
// not status objects are counted and skipped, so a log survives a stray
// write.
func Read(r io.Reader) (readings []*smobot.Status, skipped int, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var st smobot.Status
		if json.Unmarshal([]byte(line), &st) != nil || st.Timestamp.IsZero() {
			skipped++
			continue
		}
		readings = append(readings, &st)
	}
	return readings, skipped, sc.Err()
}

// Summarize describes the cook the readings record. They must be in time
// order, as a log is.
func Summarize(readings []*smobot.Status, opts Options) (*Summary, error) {
	if len(readings) == 0 {
		return nil, errors.New("the log has no readings")
	}
	first, last := readings[0], readings[len(readings)-1]
	for _, st := range readings {
		if st.Units != last.Units {
			return nil, fmt.Errorf("the log mixes units (%q and %q)", st.Units, last.Units)
		}
	}
	s := &Summary{
		Readings: len(readings), Units: last.Units,
		Start: first.Timestamp, End: last.Timestamp,
		DurationSeconds: int(last.Timestamp.Sub(first.Timestamp).Seconds()),
	}
	s.Grill = pit(readings, opts.Tolerance)
	s.Food1 = food(readings, func(st *smobot.Status) *int { return st.Food1Temp }, opts.Food1Target, opts.Window)
	s.Food2 = food(readings, func(st *smobot.Status) *int { return st.Food2Temp }, opts.Food2Target, opts.Window)

	var damperSum, damperN int
	for _, st := range readings {
		if st.DamperPercent != nil {
			damperSum += *st.DamperPercent
			damperN++
			s.Damper = &Damper{Last: *st.DamperPercent}
		}
		if st.LidOpen != nil && *st.LidOpen {
			s.LidOpenReadings++
		}
	}
	if s.Damper != nil {
		s.Damper.Avg = round1(float64(damperSum) / float64(damperN))
	}
	return s, nil
}

func pit(readings []*smobot.Status, tolerance int) *Pit {
	var (
		p               *Pit
		sum, n          int
		active, inRange int
	)
	for _, st := range readings {
		if st.Setpoint != nil && p != nil {
			p.Setpoint = st.Setpoint
		}
		if st.GrillTemp == nil {
			continue
		}
		g := *st.GrillTemp
		if p == nil {
			p = &Pit{Min: g, Max: g, Tolerance: tolerance, Setpoint: st.Setpoint}
		}
		p.Min, p.Max, p.Last = min(p.Min, g), max(p.Max, g), g
		sum += g
		n++
		if st.Active() && st.Setpoint != nil {
			active++
			if gap := g - *st.Setpoint; gap >= -tolerance && gap <= tolerance {
				inRange++
			}
		}
	}
	if p == nil {
		return nil
	}
	p.Avg = round1(float64(sum) / float64(n))
	if active > 0 {
		p.InRangePercent = new(round1(100 * float64(inRange) / float64(active)))
	}
	return p
}

func food(readings []*smobot.Status, pick func(*smobot.Status) *int, target *int, window time.Duration) *Food {
	type point struct {
		at time.Time
		v  int
	}
	var points []point
	for _, st := range readings {
		if v := pick(st); v != nil {
			points = append(points, point{st.Timestamp, *v})
		}
	}
	if len(points) == 0 {
		return nil
	}
	end := points[len(points)-1]
	f := &Food{First: points[0].v, Last: end.v, Max: points[0].v, Target: target}
	for _, p := range points {
		f.Max = max(f.Max, p.v)
	}

	// Rate: from the earliest reading inside the window to the last.
	from := end
	for _, p := range points {
		if end.at.Sub(p.at) <= window {
			from = p
			break
		}
	}
	if span := end.at.Sub(from.at); span >= minRateSpan {
		f.RatePerHour = new(round1(float64(end.v-from.v) / span.Hours()))
	}

	if target == nil {
		return f
	}
	f.Reached = end.v >= *target
	if !f.Reached && f.RatePerHour != nil && *f.RatePerHour > 0 {
		secs := int(float64(*target-end.v) / *f.RatePerHour * 3600)
		f.ETASeconds = &secs
		f.ETA = new(end.at.Add(time.Duration(secs) * time.Second))
	}
	return f
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
