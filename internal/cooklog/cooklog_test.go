package cooklog

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// line renders one log line, minute m into the cook.
func line(m int, state string, grill, set int, food1 string) string {
	at := time.Date(2026, 7, 4, 8, 0, 0, 0, time.UTC).Add(time.Duration(m) * time.Minute)
	damper, lid := "40", "false"
	if state == "inactive" {
		damper, lid = "null", "null"
	}
	return fmt.Sprintf(`{"host":"h","timestamp":%q,"units":"f","state":%q,"grill_temp":%d,"setpoint":%d,`+
		`"food1_temp":%s,"food2_temp":null,"damper_percent":%s,"lid_open":%s}`,
		at.Format(time.RFC3339), state, grill, set, food1, damper, lid)
}

func TestSummarize(t *testing.T) {
	var log strings.Builder
	log.WriteString(line(0, "inactive", 70, 250, "null") + "\n")
	// Pit comes up over half an hour, then holds; food rises 12 degrees an hour.
	for m := 10; m <= 180; m += 10 {
		grill := min(250, 100+m*5)
		fmt.Fprintln(&log, line(m, "active", grill, 250, fmt.Sprint(40+m/5)))
	}
	log.WriteString("\nnot json\n")

	readings, skipped, err := Read(strings.NewReader(log.String()))
	if err != nil || len(readings) != 19 || skipped != 1 {
		t.Fatalf("Read = %d readings, %d skipped, %v; want 19, 1, nil", len(readings), skipped, err)
	}
	target := 203
	s, err := Summarize(readings, Options{Window: 30 * time.Minute, Tolerance: 15, Food1Target: &target})
	if err != nil {
		t.Fatal(err)
	}

	if s.Readings != 19 || s.DurationSeconds != 3*3600 || s.Units != "f" {
		t.Errorf("summary header = %+v", s)
	}
	g := s.Grill
	if g.Min != 70 || g.Max != 250 || g.Last != 250 || *g.Setpoint != 250 {
		t.Errorf("grill = %+v", g)
	}
	// Active readings: m=10 (150) and m=20 (200) are out of range, 16 of 18 in.
	if g.InRangePercent == nil || *g.InRangePercent != 88.9 {
		t.Errorf("in-range = %v, want 88.9", g.InRangePercent)
	}
	f := s.Food1
	if f.First != 42 || f.Last != 76 || f.Max != 76 {
		t.Errorf("food1 = %+v", f)
	}
	if f.RatePerHour == nil || *f.RatePerHour != 12 {
		t.Fatalf("rate = %v, want 12/h", f.RatePerHour)
	}
	// 127 degrees to go at 12 an hour.
	if f.Reached || f.ETASeconds == nil || *f.ETASeconds != 127*3600/12 {
		t.Errorf("eta = %v (reached %v), want %d s", f.ETASeconds, f.Reached, 127*3600/12)
	}
	if s.Food2 != nil {
		t.Errorf("food2 = %+v, want nil for a probe that never read", s.Food2)
	}
	if s.Damper == nil || s.Damper.Last != 40 {
		t.Errorf("damper = %+v", s.Damper)
	}
}

func TestSummarizeEdges(t *testing.T) {
	if _, err := Summarize(nil, Options{}); err == nil {
		t.Error("an empty log should be an error")
	}

	// Too little history for a rate, and a target already passed.
	readings, _, _ := Read(strings.NewReader(
		line(0, "active", 250, 250, "204") + "\n" + line(2, "active", 250, 250, "205") + "\n"))
	target := 203
	s, err := Summarize(readings, Options{Window: 30 * time.Minute, Food1Target: &target})
	if err != nil {
		t.Fatal(err)
	}
	if f := s.Food1; f.RatePerHour != nil || !f.Reached || f.ETA != nil {
		t.Errorf("food1 = %+v, want no rate, reached, no ETA", f)
	}

	// A stalled probe gets no ETA rather than a divide by zero or a date in
	// the next century.
	readings, _, _ = Read(strings.NewReader(
		line(0, "active", 250, 250, "160") + "\n" + line(30, "active", 250, 250, "160") + "\n"))
	s, _ = Summarize(readings, Options{Window: 30 * time.Minute, Food1Target: &target})
	if f := s.Food1; f.RatePerHour == nil || *f.RatePerHour != 0 || f.ETA != nil {
		t.Errorf("stalled food1 = %+v, want a zero rate and no ETA", f)
	}

	mixed := strings.Replace(line(5, "active", 120, 120, "60"), `"units":"f"`, `"units":"c"`, 1)
	readings, _, _ = Read(strings.NewReader(line(0, "active", 250, 250, "160") + "\n" + mixed + "\n"))
	if _, err := Summarize(readings, Options{}); err == nil {
		t.Error("a log that mixes units should be an error")
	}
}
