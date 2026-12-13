package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/sim"
)

func simulateCommand() *cli.Command {
	return &cli.Command{
		Name:  "simulate",
		Usage: "run a simulated Smobot to try commands against",
		Description: "Serves the Smobot's local API from this machine, with a simple model of\n" +
			"a cook behind it: the pit climbs to the setpoint and the food probes\n" +
			"follow. It behaves like the real device, quirks included (setpoint only\n" +
			"while active, always \"OK\", rounded down to a multiple of 5). Point any\n" +
			"other command at it with --host:\n\n" +
			"   smobotctl simulate --speed 60 &\n" +
			"   smobotctl --host 127.0.0.1:8266 watch\n\n" +
			"Runs until interrupted.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "listen", Usage: "address to serve on", Value: "127.0.0.1:8266"},
			&cli.FloatFlag{Name: "speed", Usage: "simulated seconds per real second (60 = an hour per minute)", Value: 1},
			&cli.BoolFlag{Name: "inactive", Usage: "start with no cook running, like a device not on a grill"},
			&cli.IntFlag{Name: "setpoint", Usage: "starting setpoint", Value: 250},
			&cli.FloatFlag{Name: "ambient", Usage: "starting pit temperature", Value: 70},
			&cli.FloatFlag{Name: "food1", Usage: "starting food probe 1 temperature (unplugged if not set)"},
			&cli.FloatFlag{Name: "food2", Usage: "starting food probe 2 temperature (unplugged if not set)"},
			&cli.DurationFlag{Name: "latency", Usage: "delay every response, to imitate the device's slow server"},
		},
		Action: simulate,
	}
}

func simulate(ctx context.Context, cmd *cli.Command) error {
	opts := sim.Options{
		Active:   !cmd.Bool("inactive"),
		Setpoint: cmd.Int("setpoint"),
		Ambient:  cmd.Float("ambient"),
		Speed:    cmd.Float("speed"),
		Latency:  cmd.Duration("latency"),
	}
	if opts.Speed < 1 {
		return usageErrorf("--speed must be at least 1")
	}
	if cmd.IsSet("food1") {
		opts.Food1 = new(cmd.Float("food1"))
	}
	if cmd.IsSet("food2") {
		opts.Food2 = new(cmd.Float("food2"))
	}

	ln, err := net.Listen("tcp", cmd.String("listen"))
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cmd.String("listen"), err)
	}
	host := ln.Addr().String()
	info := map[string]any{"host": host, "speed": opts.Speed, "active": opts.Active}
	if err := emit(cmd, info, func(w io.Writer) error {
		_, err := fmt.Fprintf(w, "simulated Smobot on %s (speed %gx); try: smobotctl --host %s status\n",
			host, opts.Speed, host)
		return err
	}); err != nil {
		return err
	}

	srv := &http.Server{Handler: sim.New(opts).Handler(), ReadHeaderTimeout: 10 * time.Second}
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
