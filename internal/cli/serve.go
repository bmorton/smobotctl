package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/smobot"
)

func serveCommand() *cli.Command {
	return &cli.Command{
		Name:  "serve",
		Usage: "poll the device and share the readings over HTTP (Prometheus metrics, JSON)",
		Description: "Polls the device on an interval and serves the latest reading to anyone\n" +
			"who asks, so that Prometheus, Grafana, Home Assistant, and scripts can all\n" +
			"watch one cook through a single poller instead of each querying a device\n" +
			"that handles one request at a time.\n\n" +
			"   /metrics   Prometheus text format\n" +
			"   /status    the latest reading, same JSON as `smobotctl -o json status`\n" +
			"   /healthz   200 while the last poll succeeded, 503 otherwise\n\n" +
			"There is no authentication: like the device, it trusts the network. It\n" +
			"listens on localhost unless told otherwise, and is read-only.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "listen", Usage: "address to serve on", Value: "127.0.0.1:9464"},
			&cli.DurationFlag{Name: "interval", Aliases: []string{"i"}, Usage: "time between polls", Value: 30 * time.Second},
		},
		Action: serve,
	}
}

// poller holds the latest reading for the HTTP handlers.
type poller struct {
	mu          sync.RWMutex
	host        string
	units       string
	last        *smobot.Status // the last successful reading
	up          bool           // whether the most recent poll succeeded
	lastSuccess time.Time
	failures    int
}

func (p *poller) record(st *smobot.Status, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		p.up = false
		p.failures++
		return
	}
	p.up, p.last, p.lastSuccess = true, st, time.Now()
}

func serve(ctx context.Context, cmd *cli.Command) error {
	interval := cmd.Duration("interval")
	if interval < time.Second {
		return usageErrorf("--interval must be at least 1s")
	}
	t, err := resolveTarget(cmd)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cmd.String("listen"))
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cmd.String("listen"), err)
	}
	p := &poller{host: t.Host(), units: string(t.units)}

	// First reading before serving, so a bad host fails fast instead of
	// exporting nothing.
	st, err := t.status(ctx)
	if err != nil {
		_ = ln.Close()
		return err
	}
	p.record(st, nil)

	info := map[string]any{"listen": ln.Addr().String(), "device": t.Host(), "interval_seconds": interval.Seconds()}
	if err := emit(cmd, info, func(w io.Writer) error {
		_, err := fmt.Fprintf(w, "serving %s on http://%s (/metrics, /status, /healthz), polling every %s\n",
			t.Host(), ln.Addr(), interval)
		return err
	}); err != nil {
		return err
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				p.record(t.status(ctx))
			}
		}
	}()

	srv := &http.Server{Handler: p.handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (p *poller) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = io.WriteString(w, p.metrics())
	})
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, _ *http.Request) {
		p.mu.RLock()
		st, up := p.last, p.up
		p.mu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		if !up {
			// The body is still the last good reading; its timestamp says
			// how old it is.
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_ = json.NewEncoder(w).Encode(st)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		p.mu.RLock()
		up := p.up
		p.mu.RUnlock()
		if !up {
			http.Error(w, "device unreachable", http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, "ok\n")
	})
	return mux
}

// metrics renders the latest reading in the Prometheus text format. Readings
// the device is not reporting are left out rather than exported as zero, and
// nothing but smobot_up and the counters is exported while it is unreachable,
// so a stale temperature cannot be mistaken for a live one.
func (p *poller) metrics() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	var b strings.Builder
	labels := fmt.Sprintf(`host=%q`, p.host)
	gauge := func(name, help, extra string, v float64) {
		l := labels
		if extra != "" {
			l += "," + extra
		}
		fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s gauge\n%s{%s} %g\n", name, help, name, name, l, v)
	}
	b2f := func(v bool) float64 {
		if v {
			return 1
		}
		return 0
	}
	gauge("smobot_up", "Whether the last poll of the device succeeded.", "", b2f(p.up))
	fmt.Fprintf(&b, "# HELP smobot_poll_failures_total Polls of the device that failed.\n"+
		"# TYPE smobot_poll_failures_total counter\nsmobot_poll_failures_total{%s} %d\n", labels, p.failures)
	gauge("smobot_last_success_timestamp_seconds", "Unix time of the last successful poll.", "",
		float64(p.lastSuccess.Unix()))
	if !p.up || p.last == nil {
		return b.String()
	}
	st := p.last
	unitLabel := fmt.Sprintf(`unit=%q`, p.units)
	gauge("smobot_active", "Whether the controller is running a cook.", "", b2f(st.Active()))
	temps := []struct {
		name, help, extra string
		v                 *int
	}{
		{"smobot_grill_temperature", "Grill (pit) temperature, in the device's unit.", unitLabel, st.GrillTemp},
		{"smobot_setpoint_temperature", "Target grill temperature, in the device's unit.", unitLabel, st.Setpoint},
		{"smobot_damper_percent", "Damper opening, 0-100.", "", st.DamperPercent},
		{"smobot_control_error", "Setpoint minus grill temperature, as the controller sees it.", unitLabel, st.ControlError},
	}
	for _, m := range temps {
		if m.v != nil {
			gauge(m.name, m.help, m.extra, float64(*m.v))
		}
	}
	// One metric family with a probe label; HELP and TYPE are written once.
	wrote := false
	for i, v := range []*int{st.Food1Temp, st.Food2Temp} {
		if v == nil {
			continue
		}
		if !wrote {
			b.WriteString("# HELP smobot_food_temperature Food probe temperature, in the device's unit.\n" +
				"# TYPE smobot_food_temperature gauge\n")
			wrote = true
		}
		fmt.Fprintf(&b, "smobot_food_temperature{%s,%s,probe=\"%d\"} %d\n", labels, unitLabel, i+1, *v)
	}
	if st.LidOpen != nil {
		gauge("smobot_lid_open", "Whether the controller reports the lid open.", "", b2f(*st.LidOpen))
	}
	return b.String()
}
