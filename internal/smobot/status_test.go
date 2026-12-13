package smobot

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseStatusActive(t *testing.T) {
	st, err := ParseStatus([]byte(`{"time":"01:23:45","grl":229,"fd1":203,"fd2":999,"err":21,"p":12,"i":34,
		"d":0,"dpr":52,"ld":0,"set":250,"ds":1,"sot":0,"kp":110,"ki":50,"kd":100,"flg":0}`))
	if err != nil {
		t.Fatal(err)
	}
	if st.State != StateActive {
		t.Errorf("State = %q, want active", st.State)
	}
	if st.GrillTemp == nil || *st.GrillTemp != 229 {
		t.Errorf("GrillTemp = %v, want 229", st.GrillTemp)
	}
	if st.Setpoint == nil || *st.Setpoint != 250 {
		t.Errorf("Setpoint = %v, want 250", st.Setpoint)
	}
	if st.Food1Temp == nil || *st.Food1Temp != 203 {
		t.Errorf("Food1Temp = %v, want 203", st.Food1Temp)
	}
	if st.Food2Temp != nil {
		t.Errorf("Food2Temp = %d, want nil for the 999 sentinel", *st.Food2Temp)
	}
	if st.LidOpen == nil || *st.LidOpen {
		t.Errorf("LidOpen = %v, want false", st.LidOpen)
	}
	if st.ControlError == nil || *st.ControlError != 21 {
		t.Errorf("ControlError = %v, want 21", st.ControlError)
	}
	if st.DamperPercent == nil || *st.DamperPercent != 52 {
		t.Errorf("DamperPercent = %v, want 52", st.DamperPercent)
	}
	if st.PID.D == nil || *st.PID.D != 0 {
		t.Errorf("PID.D = %v, want 0", st.PID.D)
	}
	if st.CookTimeSeconds == nil || *st.CookTimeSeconds != 5025 {
		t.Errorf("CookTimeSeconds = %v, want 5025", st.CookTimeSeconds)
	}
	if st.Raw["grl"] == nil {
		t.Error("Raw payload was not preserved")
	}
}

// The inactive payload documented by the upstream Python client: the grill
// probe reads ambient, a setpoint is stored, and ld is 1 with no lid event.
func TestParseStatusInactive(t *testing.T) {
	st, err := ParseStatus([]byte(`{"time":"00:00:00","grl":22,"fd1":999,"fd2":999,"err":999,"p":999,
		"i":999,"d":999,"dpr":999,"ld":1,"set":220,"ds":0,"sot":0,"kp":110,"ki":50,"kd":100,"flg":0}`))
	if err != nil {
		t.Fatal(err)
	}
	if st.State != StateInactive || st.Active() {
		t.Errorf("State = %q, want inactive", st.State)
	}
	if st.ControlError != nil || st.DamperPercent != nil || st.PID.P != nil || st.PID.D != nil {
		t.Errorf("sentinel readings should be nil: %+v", st)
	}
	if st.LidOpen != nil {
		t.Errorf("LidOpen = %v, want nil while inactive", *st.LidOpen)
	}
	if st.Setpoint == nil || *st.Setpoint != 220 {
		t.Errorf("Setpoint = %v, want the stored 220", st.Setpoint)
	}
	if st.PID.Kp == nil || *st.PID.Kp != 110 {
		t.Errorf("Kp = %v, want 110", st.PID.Kp)
	}
}

// Some firmware serializes numbers as strings; "0" must not read as true.
func TestParseStatusStringNumbers(t *testing.T) {
	st, err := ParseStatus([]byte(`{"time":"00:10:00","grl":"225","fd1":"999","ld":"0","set":"225","ds":"1"}`))
	if err != nil {
		t.Fatal(err)
	}
	if st.GrillTemp == nil || *st.GrillTemp != 225 {
		t.Errorf("GrillTemp = %v, want 225", st.GrillTemp)
	}
	if st.Food1Temp != nil {
		t.Errorf("Food1Temp = %d, want nil", *st.Food1Temp)
	}
	if !st.Active() {
		t.Errorf("State = %q, want active", st.State)
	}
	if st.LidOpen == nil || *st.LidOpen {
		t.Errorf("LidOpen = %v, want false", st.LidOpen)
	}
	if st.Food2Temp != nil || st.PID.Kp != nil {
		t.Error("missing fields should be nil")
	}
}

func TestParseStatusRejectsOtherDevices(t *testing.T) {
	for _, body := range []string{`{"hello":"world"}`, `<html>router</html>`, `[]`, ``} {
		if _, err := ParseStatus([]byte(body)); err == nil {
			t.Errorf("ParseStatus(%q) succeeded, want an error", body)
		}
	}
}

func TestNewClientHosts(t *testing.T) {
	for host, want := range map[string]string{
		"192.168.1.50":          "192.168.1.50",
		" 192.168.1.50:8080 ":   "192.168.1.50:8080",
		"http://smobot.lan/foo": "smobot.lan",
	} {
		c, err := NewClient(host, 0)
		if err != nil {
			t.Errorf("NewClient(%q): %v", host, err)
			continue
		}
		if c.Host() != want {
			t.Errorf("NewClient(%q).Host() = %q, want %q", host, c.Host(), want)
		}
	}
	for _, host := range []string{"", "  ", "http://"} {
		if _, err := NewClient(host, 0); err == nil {
			t.Errorf("NewClient(%q) succeeded, want an error", host)
		}
	}
}

func TestClientErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	c, err := NewClient(srv.URL, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	var httpErr *HTTPError
	if _, err := c.Status(context.Background()); !errors.As(err, &httpErr) || httpErr.Status != 500 {
		t.Errorf("Status against a 500 = %v, want an HTTPError with status 500", err)
	}
	srv.Close()

	if _, err := c.Status(context.Background()); !errors.Is(err, ErrUnreachable) {
		t.Errorf("Status against a closed port = %v, want ErrUnreachable", err)
	}
}

// The device takes the setpoint form-encoded and answers a bare "OK".
func TestSetSetpointEncoding(t *testing.T) {
	var contentType, form string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		form = r.PostFormValue("setpoint")
		_, _ = w.Write([]byte("OK\n"))
	}))
	defer srv.Close()
	c, err := NewClient(srv.URL, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.SetSetpoint(context.Background(), 275)
	if err != nil || resp != "OK" {
		t.Errorf("SetSetpoint = %q, %v; want OK", resp, err)
	}
	if contentType != "application/x-www-form-urlencoded" || form != "275" {
		t.Errorf("sent Content-Type %q, setpoint %q", contentType, form)
	}
}

// A slow device gets one retry on reads.
func TestStatusRetriesTimeout(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			time.Sleep(400 * time.Millisecond)
		}
		_, _ = w.Write([]byte(`{"grl":225,"set":225,"ds":1}`))
	}))
	defer srv.Close()
	c, err := NewClient(srv.URL, 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Status(context.Background()); err != nil {
		t.Errorf("Status after one timeout = %v, want success on retry", err)
	}
}
