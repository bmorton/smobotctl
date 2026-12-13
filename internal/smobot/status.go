package smobot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Sentinel is the value the device reports for a reading it does not have
// (an unplugged probe, a PID term while inactive, ...).
const Sentinel = 999

// Controller states, from the payload's ds field.
const (
	StateActive   = "active"   // controlling the damper towards the setpoint
	StateInactive = "inactive" // powered and reporting, but not controlling
)

// Status is the normalized form of the device's /ajax/smobot payload.
// Readings the device does not report are nil.
//
// Temperatures are in whatever unit the device is configured for. The payload
// does not say which, so the caller has to know.
type Status struct {
	Host      string    `json:"host"`
	Timestamp time.Time `json:"timestamp"`
	// Units is "f" or "c": the unit the temperatures are assumed to be in.
	// It comes from the caller's configuration, not from the device.
	Units     string `json:"units"`
	State     string `json:"state"`
	GrillTemp *int   `json:"grill_temp"`
	Setpoint  *int   `json:"setpoint"`
	Food1Temp *int   `json:"food1_temp"`
	Food2Temp *int   `json:"food2_temp"`
	// ControlError is setpoint minus grill temperature as the controller
	// sees it. It is not a fault code.
	ControlError *int `json:"control_error"`
	// DamperPercent is how far open the damper is, 0-100.
	DamperPercent *int `json:"damper_percent"`
	// LidOpen is the controller's lid-open detection. It is only meaningful,
	// and only set, while active.
	LidOpen         *bool          `json:"lid_open"`
	CookTime        string         `json:"cook_time"`
	CookTimeSeconds *int           `json:"cook_time_seconds"`
	PID             PID            `json:"pid"`
	Raw             map[string]any `json:"raw"`
}

// PID holds the controller's live term outputs (P, I, D) and gains (Kp, Ki,
// Kd). Their scaling is undocumented, so they are passed through unchanged.
type PID struct {
	P  *int `json:"p"`
	I  *int `json:"i"`
	D  *int `json:"d"`
	Kp *int `json:"kp"`
	Ki *int `json:"ki"`
	Kd *int `json:"kd"`
}

// Active reports whether the controller is running a cook. Setpoint changes
// are only honored while it is.
func (s *Status) Active() bool { return s.State == StateActive }

// ParseStatus normalizes a raw /ajax/smobot payload.
func ParseStatus(body []byte) (*Status, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, fmt.Errorf("decode status payload: %w", err)
	}
	// Every known firmware reports the grill reading; a JSON object without
	// it came from something that is not a Smobot.
	if _, ok := fields["grl"]; !ok {
		return nil, fmt.Errorf("status payload has no %q field: not a Smobot?", "grl")
	}

	raw := make(map[string]any, len(fields))
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode status payload: %w", err)
	}

	s := &Status{
		GrillTemp:     reading(fields, "grl"),
		Food1Temp:     reading(fields, "fd1"),
		Food2Temp:     reading(fields, "fd2"),
		ControlError:  reading(fields, "err"),
		DamperPercent: reading(fields, "dpr"),
		PID: PID{
			P:  reading(fields, "p"),
			I:  reading(fields, "i"),
			D:  reading(fields, "d"),
			Kp: reading(fields, "kp"),
			Ki: reading(fields, "ki"),
			Kd: reading(fields, "kd"),
		},
		Raw: raw,
	}
	if set := reading(fields, "set"); set != nil && *set > 0 {
		s.Setpoint = set
	}

	s.State = StateInactive
	if ds, ok := flexInt(fields["ds"]); ok {
		if ds == 1 {
			s.State = StateActive
		}
	} else if s.Setpoint != nil && s.DamperPercent != nil {
		// No ds field: a damper position is only reported while controlling.
		s.State = StateActive
	}

	if s.Active() {
		ld, ok := flexInt(fields["ld"])
		if !ok {
			ld, ok = flexInt(fields["LID"]) // seen on some firmware
		}
		if ok {
			s.LidOpen = new(ld != 0)
		}
	}

	s.CookTime = flexString(fields["time"])
	if secs, ok := parseClock(s.CookTime); ok {
		s.CookTimeSeconds = &secs
	}
	return s, nil
}

// reading returns the integer at key, or nil when it is absent, malformed, or
// the not-reported sentinel.
func reading(fields map[string]json.RawMessage, key string) *int {
	v, ok := flexInt(fields[key])
	if !ok || v == Sentinel {
		return nil
	}
	return &v
}

// flexInt decodes a JSON number or a numeric string: some firmware versions
// serialize numeric fields as strings.
func flexInt(raw json.RawMessage) (int, bool) {
	s := strings.Trim(strings.TrimSpace(string(raw)), `"`)
	if s == "" || s == "null" {
		return 0, false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return int(f), true
}

func flexString(raw json.RawMessage) string {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return strings.TrimSpace(string(raw))
}

// parseClock converts the device's HH:MM:SS cook time to seconds.
func parseClock(s string) (int, bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, false
	}
	total := 0
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return 0, false
		}
		total = total*60 + n
	}
	return total, true
}
