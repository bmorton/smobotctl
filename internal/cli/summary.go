package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/cooklog"
)

func summaryCommand() *cli.Command {
	return &cli.Command{
		Name:      "summary",
		Usage:     "summarize a cook from a log written by `watch --log`",
		ArgsUsage: "<file|->",
		Description: "Reads a log of readings and reports how the cook has gone: how long, how\n" +
			"well the pit held its setpoint, where each food probe started and is now,\n" +
			"how fast it is rising, and when it should reach a target.\n\n" +
			"   smobotctl watch --log brisket.jsonl -i 30s &\n" +
			"   smobotctl summary brisket.jsonl --food1-target 203\n\n" +
			"It needs no device, so it also works after the cook. `-` reads the log\n" +
			"from stdin. The ETA extends the recent rate of rise in a straight line:\n" +
			"good near the end of a cook, badly wrong before or during the stall.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "food1-target", Usage: "estimate when food probe 1 reaches this temperature"},
			&cli.StringFlag{Name: "food2-target", Usage: "estimate when food probe 2 reaches this temperature"},
			&cli.DurationFlag{Name: "window", Usage: "how far back the rate of rise looks", Value: 30 * time.Minute},
			&cli.IntFlag{Name: "tolerance", Usage: "degrees from the setpoint that still count as in range", Value: 15},
		},
		Action: summary,
	}
}

func summary(_ context.Context, cmd *cli.Command) error {
	if cmd.NArg() != 1 {
		return usageErrorf("summary takes one log file, or - for stdin")
	}
	in := cmd.Root().Reader
	if path := cmd.Args().First(); path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return usageErrorf("%v", err)
		}
		defer func() { _ = f.Close() }()
		in = f
	}
	readings, skipped, err := cooklog.Read(in)
	if err != nil {
		return fmt.Errorf("read log: %w", err)
	}
	if len(readings) == 0 {
		return usageErrorf("the log has no readings; write one with `smobotctl watch --log <file>`")
	}
	u := unit(readings[len(readings)-1].Units)
	opts := cooklog.Options{Window: cmd.Duration("window"), Tolerance: cmd.Int("tolerance")}
	for flag, dest := range map[string]**int{"food1-target": &opts.Food1Target, "food2-target": &opts.Food2Target} {
		if !cmd.IsSet(flag) {
			continue
		}
		v, err := parseTemp(cmd.String(flag), parseUnitsOr(string(u), fahrenheit))
		if err != nil {
			return usageErrorf("--%s: %v", flag, err)
		}
		*dest = &v
	}
	s, err := cooklog.Summarize(readings, opts)
	if err != nil {
		return usageErrorf("%v", err)
	}
	s.Skipped = skipped
	return emit(cmd, s, func(w io.Writer) error { return writeSummary(w, s) })
}

func writeSummary(w io.Writer, s *cooklog.Summary) error {
	u := parseUnitsOr(s.Units, fahrenheit)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(tw, "Cook\t%s over %d readings, from %s\n",
		time.Duration(s.DurationSeconds)*time.Second, s.Readings, s.Start.Local().Format("Jan 2 15:04"))
	if g := s.Grill; g != nil {
		_, _ = fmt.Fprintf(tw, "Grill\t%s now, %s-%s, setpoint %s\n",
			formatTemp(&g.Last, u), formatTemp(&g.Min, u), formatTemp(&g.Max, u), formatTemp(g.Setpoint, u))
		if g.InRangePercent != nil {
			_, _ = fmt.Fprintf(tw, "\twithin %d%s of setpoint %.0f%% of the time\n", g.Tolerance, u.label(), *g.InRangePercent)
		}
	}
	writeFood(tw, "Food 1", s.Food1, u)
	writeFood(tw, "Food 2", s.Food2, u)
	if d := s.Damper; d != nil {
		_, _ = fmt.Fprintf(tw, "Damper\t%d%% now, %.0f%% average\n", d.Last, d.Avg)
	}
	if s.LidOpenReadings > 0 {
		_, _ = fmt.Fprintf(tw, "Lid\topen in %d readings\n", s.LidOpenReadings)
	}
	return tw.Flush()
}

func writeFood(w io.Writer, label string, f *cooklog.Food, u unit) {
	if f == nil {
		return
	}
	line := fmt.Sprintf("%s now, from %s", formatTemp(&f.Last, u), formatTemp(&f.First, u))
	if f.RatePerHour != nil {
		line += fmt.Sprintf(", %+.1f%s/h", *f.RatePerHour, u.label())
	}
	_, _ = fmt.Fprintf(w, "%s\t%s\n", label, line)
	switch {
	case f.Target == nil:
	case f.Reached:
		_, _ = fmt.Fprintf(w, "\treached %s\n", formatTemp(f.Target, u))
	case f.ETA != nil:
		_, _ = fmt.Fprintf(w, "\t%s in about %s (%s) at this rate\n", formatTemp(f.Target, u),
			(time.Duration(*f.ETASeconds) * time.Second).Round(time.Minute), f.ETA.Local().Format("15:04"))
	default:
		_, _ = fmt.Fprintf(w, "\tno estimate for %s: not rising, or too little history\n", formatTemp(f.Target, u))
	}
}
