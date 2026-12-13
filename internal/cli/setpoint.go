package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/urfave/cli/v3"
)

type setpointResult struct {
	Host      string `json:"host"`
	Units     string `json:"units"`
	Requested int    `json:"requested"`
	Previous  *int   `json:"previous"`
	Setpoint  *int   `json:"setpoint"`
	// Sent is whether the write was sent; Verified is whether the device
	// then reported the requested value.
	Sent     bool `json:"sent"`
	Verified bool `json:"verified"`
	DryRun   bool `json:"dry_run"`
}

func setpointCommand() *cli.Command {
	return &cli.Command{
		Name:   "setpoint",
		Usage:  "read or change the grill target temperature",
		Action: groupAction,
		Commands: []*cli.Command{
			{
				Name:  "get",
				Usage: "print the current setpoint",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					t, err := resolveTarget(cmd)
					if err != nil {
						return err
					}
					st, err := t.status(ctx)
					if err != nil {
						return err
					}
					v := map[string]any{"host": st.Host, "units": st.Units, "setpoint": st.Setpoint, "state": st.State}
					return emit(cmd, v, func(w io.Writer) error {
						_, err := fmt.Fprintln(w, formatTemp(st.Setpoint, t.units))
						return err
					})
				},
			},
			{
				Name:      "set",
				Usage:     "change the setpoint",
				ArgsUsage: "<temperature>",
				Description: "The temperature is a number with an optional unit suffix: 225, 225f or\n" +
					"107c. A bare number is in the device's unit (--units, default f); a\n" +
					"suffix in the other unit is converted.\n\n" +
					"The device only accepts a setpoint while a cook is active, and it\n" +
					"answers OK even when it ignores or adjusts the value (its own UI uses\n" +
					"steps of 5). So smobotctl refuses to send while the controller is\n" +
					"inactive, and reads the setpoint back afterwards: if the device does\n" +
					"not report the requested value, the command exits 5.",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "dry-run", Usage: "show what would be sent without sending it"},
					&cli.BoolFlag{Name: "no-verify", Usage: "do not read the setpoint back after sending"},
					&cli.BoolFlag{
						Name:  "force",
						Usage: "send even if the controller is inactive or the value is outside the device's 100-800°F range",
					},
				},
				Action: setSetpoint,
			},
		},
	}
}

// setpointOptions are the switches of `setpoint set`.
type setpointOptions struct {
	dryRun, noVerify, force bool
}

func setSetpoint(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() != 1 {
		return usageErrorf("setpoint set takes exactly one temperature, e.g. `smobotctl setpoint set 225`")
	}
	t, err := resolveTarget(cmd)
	if err != nil {
		return err
	}
	res, err := t.changeSetpoint(ctx, cmd.Args().First(), setpointOptions{
		dryRun: cmd.Bool("dry-run"), noVerify: cmd.Bool("no-verify"), force: cmd.Bool("force"),
	})
	if err != nil {
		return err
	}
	return emit(cmd, res, func(w io.Writer) error {
		change := fmt.Sprintf("%s: %s -> %s",
			res.Host, formatTemp(res.Previous, t.units), formatTemp(&res.Requested, t.units))
		switch {
		case res.DryRun:
			_, err = fmt.Fprintf(w, "would set setpoint on %s\n", change)
		case res.Verified:
			_, err = fmt.Fprintf(w, "setpoint on %s (confirmed)\n", change)
		default:
			_, err = fmt.Fprintf(w, "setpoint on %s (sent, not verified)\n", change)
		}
		return err
	})
}

// changeSetpoint validates a temperature argument against the device's range
// and state, sends it, and reads it back.
func (t *target) changeSetpoint(ctx context.Context, arg string, opts setpointOptions) (*setpointResult, error) {
	want, err := parseTemp(arg, t.units)
	if err != nil {
		return nil, usageErrorf("%v", err)
	}
	if lo, hi := setpointBounds(t.units); (want < lo || want > hi) && !opts.force {
		return nil, usageErrorf("setpoint %s is outside the device's range of %d-%d%s; pass --force to send it anyway",
			formatTemp(&want, t.units), lo, hi, t.units.label())
	}
	before, err := t.status(ctx)
	if err != nil {
		return nil, err
	}
	res := &setpointResult{
		Host: t.Host(), Units: string(t.units), Requested: want,
		Previous: before.Setpoint, Setpoint: before.Setpoint, DryRun: opts.dryRun,
	}
	if !before.Active() && !opts.force {
		return nil, &cliError{
			exit: ExitRejected, code: "inactive",
			err:  fmt.Errorf("the controller at %s is inactive and ignores setpoint changes", t.Host()),
			hint: "start a cook on the Smobot itself first; --force sends the change regardless",
		}
	}
	if !res.DryRun {
		if err := t.applySetpoint(ctx, res, !opts.noVerify); err != nil {
			return nil, err
		}
	}
	return res, nil
}

// applySetpoint sends the new setpoint and, when verify is set, re-reads the
// device until it reports the new value.
func (t *target) applySetpoint(ctx context.Context, res *setpointResult, verify bool) error {
	if _, err := t.SetSetpoint(ctx, res.Requested); err != nil {
		return err
	}
	res.Sent = true
	if !verify {
		res.Setpoint = nil // unknown until read back
		return nil
	}
	for attempt := range 3 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(2 * time.Second):
			}
		}
		st, err := t.status(ctx)
		if err != nil {
			continue
		}
		res.Setpoint = st.Setpoint
		if st.Setpoint != nil && *st.Setpoint == res.Requested {
			res.Verified = true
			return nil
		}
	}
	return &cliError{
		exit: ExitRejected, code: "not_applied",
		err: fmt.Errorf("sent setpoint %s to %s but the device reports %s",
			formatTemp(&res.Requested, t.units), res.Host, formatTemp(res.Setpoint, t.units)),
		hint: "the device adjusts values it does not accept; try a multiple of 5 within its range",
	}
}
