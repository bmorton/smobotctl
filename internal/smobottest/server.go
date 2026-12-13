// Package smobottest provides a fake Smobot for tests.
package smobottest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Device is a fake Smobot serving the local /ajax/ API.
type Device struct {
	*httptest.Server

	mu sync.Mutex
	// Payload is the status payload served at /ajax/smobot.
	payload  map[string]any
	requests []string
}

// ActivePayload is a mid-cook reading: one food probe in, one unplugged.
func ActivePayload() map[string]any {
	return map[string]any{
		"time": "01:23:45", "grl": 229, "fd1": 203, "fd2": 999, "err": 21,
		"p": 12, "i": 34, "d": 0, "dpr": 52, "ld": 0, "set": 250,
		"ds": 1, "sot": 1, "kp": 80, "ki": 60, "kd": 100, "flg": 67,
	}
}

// InactivePayload is what a powered-on controller reports with no cook
// running.
func InactivePayload() map[string]any {
	return map[string]any{
		"time": "00:00:00", "grl": 72, "fd1": 999, "fd2": 999, "err": 999,
		"p": 999, "i": 999, "d": 999, "dpr": 999, "ld": 1, "set": 220,
		"ds": 0, "sot": 0, "kp": 110, "ki": 50, "kd": 100, "flg": 0,
	}
}

// New starts a fake device serving ActivePayload. It is closed with the test.
//
// Like the real thing, it takes setpoint writes form-encoded, always answers
// "OK", ignores them while inactive, and rounds them down to a multiple of 5.
func New(t *testing.T) *Device {
	t.Helper()
	d := &Device{payload: ActivePayload()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ajax/smobot", func(w http.ResponseWriter, _ *http.Request) {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.requests = append(d.requests, "GET /ajax/smobot")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(d.payload)
	})
	mux.HandleFunc("POST /ajax/setgrillset", func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.requests = append(d.requests, "POST /ajax/setgrillset")
		// PostFormValue only reads a form-encoded body, so a JSON body is
		// silently ignored, as on the device.
		if v, err := strconv.Atoi(r.PostFormValue("setpoint")); err == nil && d.payload["ds"] == 1 {
			d.payload["set"] = v - v%5
		}
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("POST /ajax/get-networks", func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.requests = append(d.requests, "POST /ajax/get-networks reconnect="+r.PostFormValue("reconnect"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":true,"connected":true,"network":"backyard","available":[
			{"id":1,"title":"neighbour","signal":-88,"encryption":"WPA2_PSK"},
			{"id":2,"title":"backyard","signal":-61,"encryption":"WPA2_PSK"}]}`))
	})
	d.Server = httptest.NewServer(mux)
	t.Cleanup(d.Close)
	return d
}

// Host returns the device's host:port.
func (d *Device) Host() string { return strings.TrimPrefix(d.URL, "http://") }

// Set changes one field of the status payload.
func (d *Device) Set(key string, value any) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.payload[key] = value
}

// Replace swaps the whole status payload.
func (d *Device) Replace(payload map[string]any) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.payload = payload
}

// Setpoint returns the device's current setpoint.
func (d *Device) Setpoint() any {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.payload["set"]
}

// Requests returns the requests served so far, as "METHOD path".
func (d *Device) Requests() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.requests...)
}
