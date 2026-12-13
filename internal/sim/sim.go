// Package sim is a simulated Smobot: an HTTP server that speaks the device's
// local API and models a cook, so commands and automations can be tried
// without a grill.
//
// It copies the real device's quirks on purpose. Setpoint writes are
// form-encoded, always answered "OK", ignored while inactive, and rounded down
// to a multiple of 5.
package sim

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const sentinel = 999

// Thermal time constants, in simulated seconds: how quickly the pit follows
// the setpoint, how quickly it cools once inactive, and how quickly food
// follows the pit. They are tuned to look like a kamado, not to be physics.
const (
	pitRise  = 10 * time.Minute
	pitFall  = 45 * time.Minute
	foodRise = 4 * time.Hour
)

// Options configures a simulated device.
type Options struct {
	// Active starts with a cook running. An inactive device ignores setpoint
	// writes, like the real one.
	Active bool
	// Setpoint is the stored target temperature.
	Setpoint int
	// Ambient is the starting pit temperature and what an idle pit cools to.
	Ambient float64
	// Food1 and Food2 are the starting food probe temperatures; nil means
	// the probe is unplugged.
	Food1, Food2 *float64
	// Speed is how many simulated seconds pass per real second. Values
	// below 1 are treated as 1.
	Speed float64
	// Latency delays every response, to imitate the device's slow server.
	Latency time.Duration
	// SSID is the Wi-Fi network the device says it has joined.
	SSID string
	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

// Device is a simulated Smobot.
type Device struct {
	mu      sync.Mutex
	opts    Options
	last    time.Time
	active  bool
	set     int
	pit     float64
	food    [2]*float64
	elapsed time.Duration // simulated time since the cook started
}

// New returns a simulated device in its starting state.
func New(opts Options) *Device {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Speed < 1 {
		opts.Speed = 1
	}
	if opts.SSID == "" {
		opts.SSID = "simulated-network"
	}
	d := &Device{opts: opts, last: opts.Now(), active: opts.Active, set: opts.Setpoint, pit: opts.Ambient}
	for i, f := range []*float64{opts.Food1, opts.Food2} {
		if f != nil {
			v := *f
			d.food[i] = &v
		}
	}
	return d
}

// advance moves the model forward to the current time. The caller holds mu.
func (d *Device) advance() {
	now := d.opts.Now()
	dt := time.Duration(float64(now.Sub(d.last)) * d.opts.Speed)
	d.last = now
	if dt <= 0 {
		return
	}
	target, tau := d.opts.Ambient, pitFall
	if d.active {
		d.elapsed += dt
		target, tau = float64(d.set), pitRise
	}
	d.pit += (target - d.pit) * approach(dt, tau)
	for _, f := range d.food {
		if f != nil {
			*f += (d.pit - *f) * approach(dt, foodRise)
		}
	}
}

// approach is the fraction of the remaining distance a first-order system
// with time constant tau covers in dt.
func approach(dt, tau time.Duration) float64 {
	return 1 - math.Exp(-dt.Seconds()/tau.Seconds())
}

// Payload returns the current /ajax/smobot payload.
func (d *Device) Payload() map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.advance()
	p := map[string]any{
		// The real device's timer reads 00:00:00 even mid-cook.
		"time": "00:00:00",
		"grl":  round(d.pit), "fd1": probe(d.food[0]), "fd2": probe(d.food[1]),
		"set": d.set, "kp": 80, "ki": 60, "kd": 100,
		"err": sentinel, "p": sentinel, "i": sentinel, "d": sentinel, "dpr": sentinel,
		"ld": 1, "ds": 0, "sot": 0, "flg": 0,
	}
	if d.active {
		gap := float64(d.set) - d.pit
		p["err"] = round(gap)
		p["p"] = round(gap * 0.8)
		p["i"] = 25
		p["d"] = 0
		p["dpr"] = round(math.Max(0, math.Min(100, 30+gap*2)))
		p["ld"], p["ds"], p["sot"], p["flg"] = 0, 1, 1, 67
	}
	return p
}

func round(v float64) int { return int(math.Round(v)) }

func probe(f *float64) int {
	if f == nil {
		return sentinel
	}
	return round(*f)
}

// SetSetpoint applies a setpoint write the way the device does and reports
// whether it took effect.
func (d *Device) SetSetpoint(v int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.advance()
	if !d.active {
		return false
	}
	d.set = v - v%5
	return true
}

// Handler serves the device's local HTTP API.
func (d *Device) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ajax/smobot", func(w http.ResponseWriter, _ *http.Request) {
		d.writeJSON(w, d.Payload())
	})
	mux.HandleFunc("POST /ajax/setgrillset", func(w http.ResponseWriter, r *http.Request) {
		// PostFormValue only reads a form-encoded body, so a JSON body is
		// ignored, as on the device.
		if v, err := strconv.Atoi(r.PostFormValue("setpoint")); err == nil {
			d.SetSetpoint(v)
		}
		time.Sleep(d.opts.Latency)
		w.Header().Set("Connection", "close")
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("POST /ajax/get-networks", func(w http.ResponseWriter, _ *http.Request) {
		d.writeJSON(w, map[string]any{
			"status": true, "connected": true, "network": d.opts.SSID,
			"available": []map[string]any{
				{"id": 1001, "title": d.opts.SSID, "signal": -55, "encryption": "WPA2_PSK"},
				{"id": 1002, "title": "neighbour", "signal": -82, "encryption": "WPA2_PSK"},
			},
		})
	})
	return mux
}

func (d *Device) writeJSON(w http.ResponseWriter, v any) {
	time.Sleep(d.opts.Latency)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Connection", "close")
	_ = json.NewEncoder(w).Encode(v)
}
