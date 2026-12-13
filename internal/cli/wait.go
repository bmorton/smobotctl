package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/smobot"
)

// condition is one thing `wait` waits for.
type condition struct {
	name string
	met  func(st *smobot.Status) bool
}

type conditionResult struct {
	Condition string `json:"condition"`
	Met       bool   `json:"met"`
}

type waitResult struct {
	Met            bool              `json:"met"`
	ElapsedSeconds int               `json:"elapsed_seconds"`
	Conditions     []conditionResult `json:"conditions"`
	Status         *smobot.Status    `json:"status"`
}

func waitCommand() *cli.Command {
	return &cli.Command{
		Name:  "wait",
		Usage: "block until the cook reaches a condition",
		Description: "Polls the device until every given condition holds (or any one, with\n" +
			"--any), then prints the reading that satisfied it and exits 0. With\n" +
			"--deadline, gives up after that long and exits 6.\n\n" +
			"   smobotctl wait --food1 203                   # brisket is ready to probe\n" +
			"   smobotctl wait --grill-within 10 --for 10m   # pit has settled at the setpoint\n" +
			"   smobotctl wait --grill-below 200 --deadline 12h   # fire is dying\n\n" +
			"Temperatures take the same forms as `setpoint set` (225, 225f, 107c). A\n" +
			"reading the device is not reporting never satisfies a condition, so\n" +
			"waiting on an unplugged probe waits forever: set a --deadline.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "food1", Usage: "food probe 1 is at or above this temperature"},
			&cli.StringFlag{Name: "food2", Usage: "food probe 2 is at or above this temperature"},
			&cli.StringFlag{Name: "grill-above", Usage: "the pit is at or above this temperature"},
			&cli.StringFlag{Name: "grill-below", Usage: "the pit is at or below this temperature"},
			&cli.IntFlag{Name: "grill-within", Usage: "the pit is within this many degrees of the setpoint"},
			&cli.StringFlag{Name: "state", Usage: "the controller is in this state: active or inactive"},
			&cli.BoolFlag{Name: "lid-open", Usage: "the controller reports the lid open"},
			&cli.BoolFlag{Name: "any", Usage: "finish when any one condition holds, instead of all"},
			&cli.DurationFlag{Name: "for", Usage: "the conditions must hold continuously for this long"},
			&cli.DurationFlag{Name: "deadline", Usage: "give up after this long and exit 6 (0 = wait forever)"},
			&cli.DurationFlag{Name: "interval", Aliases: []string{"i"}, Usage: "time between polls", Value: 15 * time.Second},
			&cli.IntFlag{Name: "max-failures", Usage: "give up after this many consecutive failed polls (0 = never)", Value: 5},
		},
		Action: wait,
	}
}

// waitConditions builds the conditions named by the flags.
func waitConditions(cmd *cli.Command, u unit) ([]condition, error) {
	var conds []condition
	threshold := func(flag, label string, cmp func(reading, want int) bool, pick func(*smobot.Status) *int) error {
		if !cmd.IsSet(flag) {
			return nil
		}
		want, err := parseTemp(cmd.String(flag), u)
		if err != nil {
			return usageErrorf("--%s: %v", flag, err)
		}
		conds = append(conds, condition{
			name: fmt.Sprintf("%s %s", label, formatTemp(&want, u)),
			met: func(st *smobot.Status) bool {
				v := pick(st)
				return v != nil && cmp(*v, want)
			},
		})
		return nil
	}
	atLeast := func(reading, want int) bool { return reading >= want }
	atMost := func(reading, want int) bool { return reading <= want }
	for _, err := range []error{
		threshold("food1", "food1 >=", atLeast, func(st *smobot.Status) *int { return st.Food1Temp }),
		threshold("food2", "food2 >=", atLeast, func(st *smobot.Status) *int { return st.Food2Temp }),
		threshold("grill-above", "grill >=", atLeast, func(st *smobot.Status) *int { return st.GrillTemp }),
		threshold("grill-below", "grill <=", atMost, func(st *smobot.Status) *int { return st.GrillTemp }),
	} {
		if err != nil {
			return nil, err
		}
	}
	more, err := stateConditions(cmd, u)
	if err != nil {
		return nil, err
	}
	conds = append(conds, more...)
	if len(conds) == 0 {
		return nil, usageErrorf("wait needs at least one condition, e.g. `smobotctl wait --food1 203`")
	}
	return conds, nil
}

// stateConditions builds the conditions that are not plain thresholds.
func stateConditions(cmd *cli.Command, u unit) ([]condition, error) {
	var conds []condition
	if cmd.IsSet("grill-within") {
		tolerance := cmd.Int("grill-within")
		if tolerance < 0 {
			return nil, usageErrorf("--grill-within must not be negative")
		}
		conds = append(conds, condition{
			name: fmt.Sprintf("grill within %d%s of setpoint", tolerance, u.label()),
			met: func(st *smobot.Status) bool {
				if st.GrillTemp == nil || st.Setpoint == nil {
					return false
				}
				gap := *st.GrillTemp - *st.Setpoint
				return gap >= -tolerance && gap <= tolerance
			},
		})
	}
	if cmd.IsSet("state") {
		want := cmd.String("state")
		if want != smobot.StateActive && want != smobot.StateInactive {
			return nil, usageErrorf("--state must be %s or %s", smobot.StateActive, smobot.StateInactive)
		}
		conds = append(conds, condition{
			name: "state " + want,
			met:  func(st *smobot.Status) bool { return st.State == want },
		})
	}
	if cmd.Bool("lid-open") {
		conds = append(conds, condition{
			name: "lid open",
			met:  func(st *smobot.Status) bool { return st.LidOpen != nil && *st.LidOpen },
		})
	}
	return conds, nil
}

// evaluate checks every condition against a reading.
func evaluate(conds []condition, st *smobot.Status, anyOne bool) ([]conditionResult, bool) {
	results := make([]conditionResult, len(conds))
	met := 0
	for i, c := range conds {
		results[i] = conditionResult{Condition: c.name, Met: c.met(st)}
		if results[i].Met {
			met++
		}
	}
	if anyOne {
		return results, met > 0
	}
	return results, met == len(conds)
}

// waiter tracks how long the conditions have held across polls.
type waiter struct {
	conds    []condition
	anyOne   bool
	hold     time.Duration
	heldFrom time.Time
	result   waitResult
}

// observe records a reading and reports whether the wait is over.
func (w *waiter) observe(st *smobot.Status) bool {
	var ok bool
	w.result.Status = st
	w.result.Conditions, ok = evaluate(w.conds, st, w.anyOne)
	if !ok {
		w.heldFrom = time.Time{}
		return false
	}
	if w.heldFrom.IsZero() {
		w.heldFrom = time.Now()
	}
	w.result.Met = time.Since(w.heldFrom) >= w.hold
	return w.result.Met
}

// expired returns the deadline error, after printing the last reading, once
// the deadline has passed.
func (w *waiter) expired(cmd *cli.Command, start time.Time, deadline time.Duration) error {
	if deadline <= 0 || time.Since(start) < deadline {
		return nil
	}
	if err := emitWait(cmd, &w.result, start); err != nil {
		return err
	}
	return &cliError{
		exit: ExitDeadline, code: "deadline",
		err: fmt.Errorf("not reached within %s: %s", deadline, strings.Join(names(w.conds), ", ")),
	}
}

func wait(ctx context.Context, cmd *cli.Command) error {
	interval := cmd.Duration("interval")
	if interval < time.Second {
		return usageErrorf("--interval must be at least 1s")
	}
	t, err := resolveTarget(cmd)
	if err != nil {
		return err
	}
	conds, err := waitConditions(cmd, t.units)
	if err != nil {
		return err
	}
	var (
		w        = &waiter{conds: conds, anyOne: cmd.Bool("any"), hold: cmd.Duration("for")}
		deadline = cmd.Duration("deadline")
		maxFails = cmd.Int("max-failures")
		start    = time.Now()
		failures int
	)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		st, err := t.status(ctx)
		switch {
		case ctx.Err() != nil:
			return ctx.Err()
		case err != nil:
			failures++
			if maxFails > 0 && failures >= maxFails {
				return err
			}
			reportPollFailure(cmd, cmd.Root().ErrWriter, err)
		default:
			failures = 0
			if !isJSON(cmd) {
				_, _ = fmt.Fprintln(cmd.Root().Writer, watchLine(st))
			}
			if w.observe(st) {
				return emitWait(cmd, &w.result, start)
			}
		}
		if err := w.expired(cmd, start, deadline); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func names(conds []condition) []string {
	out := make([]string, len(conds))
	for i, c := range conds {
		out[i] = c.name
	}
	return out
}

func emitWait(cmd *cli.Command, result *waitResult, start time.Time) error {
	elapsed := time.Since(start).Truncate(time.Second)
	result.ElapsedSeconds = int(elapsed.Seconds())
	return emit(cmd, result, func(w io.Writer) error {
		if !result.Met {
			return nil // the deadline error says it
		}
		var met []string
		for _, c := range result.Conditions {
			if c.Met {
				met = append(met, c.Condition)
			}
		}
		_, err := fmt.Fprintf(w, "reached after %s: %s\n", elapsed, strings.Join(met, ", "))
		return err
	})
}
