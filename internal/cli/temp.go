package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// unit is a temperature unit. The device reports and accepts bare numbers in
// whichever unit it was set to on its own controls, so smobotctl never
// converts readings: the unit only labels them, and converts a setpoint
// argument given in the other unit.
type unit string

const (
	fahrenheit unit = "f"
	celsius    unit = "c"
)

func parseUnits(s string) (unit, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "f", "fahrenheit":
		return fahrenheit, nil
	case "c", "celsius":
		return celsius, nil
	}
	return "", fmt.Errorf("unknown unit %q: use f or c", s)
}

func parseUnitsOr(s string, fallback unit) unit {
	if u, err := parseUnits(s); err == nil {
		return u
	}
	return fallback
}

func (u unit) label() string { return "°" + strings.ToUpper(string(u)) }

// formatTemp renders a reading with its unit, or a dash when the device is
// not reporting it.
func formatTemp(v *int, u unit) string {
	if v == nil {
		return "-"
	}
	return strconv.Itoa(*v) + u.label()
}

// parseTemp reads a temperature argument such as "225", "225f", or "107c" and
// returns it in the device's unit. A bare number is already in that unit.
func parseTemp(s string, device unit) (int, error) {
	v := strings.ToLower(strings.TrimSpace(s))
	v = strings.ReplaceAll(v, "°", "")
	given := device
	switch {
	case strings.HasSuffix(v, "f"):
		given, v = fahrenheit, strings.TrimSuffix(v, "f")
	case strings.HasSuffix(v, "c"):
		given, v = celsius, strings.TrimSuffix(v, "c")
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid temperature %q: use a number with an optional f or c suffix, e.g. 225 or 107c", s)
	}
	switch {
	case given == celsius && device == fahrenheit:
		n = n*9/5 + 32
	case given == fahrenheit && device == celsius:
		n = (n - 32) * 5 / 9
	}
	return int(math.Round(n)), nil
}

// setpointBounds returns the range the device's own web UI allows
// (100-800°F), in the device's unit.
func setpointBounds(u unit) (lo, hi int) {
	if u == celsius {
		return 38, 427
	}
	return 100, 800
}
