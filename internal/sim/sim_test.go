package sim

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// clock is a manually advanced time source.
type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestCookProgresses(t *testing.T) {
	c := &clock{t: time.Unix(0, 0)}
	food := 40.0
	d := New(Options{Active: true, Setpoint: 250, Ambient: 70, Food1: &food, Now: c.now})

	start := d.Payload()
	if start["grl"] != 70 || start["fd1"] != 40 || start["fd2"] != 999 || start["ds"] != 1 {
		t.Fatalf("unexpected starting payload: %v", start)
	}

	c.t = c.t.Add(time.Hour)
	p := d.Payload()
	if grl := p["grl"].(int); grl < 245 || grl > 250 {
		t.Errorf("pit after an hour = %d, want it settled just under the 250 setpoint", grl)
	}
	if fd1 := p["fd1"].(int); fd1 <= 40 || fd1 >= 150 {
		t.Errorf("food after an hour = %d, want it warming but far from done", fd1)
	}
	if dpr := p["dpr"].(int); dpr < 0 || dpr > 100 {
		t.Errorf("damper = %d, want 0-100", dpr)
	}

	c.t = c.t.Add(9 * time.Hour)
	if fd1 := d.Payload()["fd1"].(int); fd1 < 200 {
		t.Errorf("food after ten hours = %d, want it past 200", fd1)
	}
}

func TestSpeedScalesTime(t *testing.T) {
	c := &clock{t: time.Unix(0, 0)}
	d := New(Options{Active: true, Setpoint: 250, Ambient: 70, Speed: 60, Now: c.now})
	c.t = c.t.Add(time.Minute) // one simulated hour
	if grl := d.Payload()["grl"].(int); grl < 245 {
		t.Errorf("pit after a minute at 60x = %d, want it near 250", grl)
	}
}

func TestInactiveIgnoresSetpoint(t *testing.T) {
	d := New(Options{Setpoint: 250, Ambient: 70})
	if d.SetSetpoint(300) {
		t.Error("an inactive device accepted a setpoint")
	}
	p := d.Payload()
	if p["set"] != 250 || p["ds"] != 0 || p["dpr"] != 999 {
		t.Errorf("unexpected inactive payload: %v", p)
	}
}

func TestHandlerQuirks(t *testing.T) {
	d := New(Options{Active: true, Setpoint: 250, Ambient: 70})
	srv := httptest.NewServer(d.Handler())
	defer srv.Close()

	post := func(contentType, body string) string {
		t.Helper()
		resp, err := http.Post(srv.URL+"/ajax/setgrillset", contentType, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		buf := make([]byte, 8)
		n, _ := resp.Body.Read(buf)
		return string(buf[:n])
	}

	if got := post("application/json", `{"setpoint":300}`); got != "OK" || d.Payload()["set"] != 250 {
		t.Errorf("a JSON body should be answered OK and ignored: %q, set %v", got, d.Payload()["set"])
	}
	form := url.Values{"setpoint": {"303"}}.Encode()
	if got := post("application/x-www-form-urlencoded", form); got != "OK" || d.Payload()["set"] != 300 {
		t.Errorf("a form body should be rounded down to 300: %q, set %v", got, d.Payload()["set"])
	}
}
