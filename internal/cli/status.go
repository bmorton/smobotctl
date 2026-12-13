package cli

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/smobot"
)

func statusCommand() *cli.Command {
	return &cli.Command{
		Name:  "status",
		Usage: "show the current grill, probe, and damper readings",
		Description: "Reads the device once. Readings the device is not reporting (an unplugged\n" +
			"probe, the damper while inactive) are shown as `-` and are null in JSON.\n\n" +
			"Temperatures are in the unit the device itself is set to. The device does\n" +
			"not say which, so smobotctl labels them with --units (default f) and the\n" +
			"JSON `units` field repeats that assumption.",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			t, err := resolveTarget(cmd)
			if err != nil {
				return err
			}
			st, err := t.status(ctx)
			if err != nil {
				return err
			}
			return emit(cmd, st, func(w io.Writer) error { return writeStatus(w, st) })
		},
	}
}

func writeStatus(w io.Writer, st *smobot.Status) error {
	u := unit(st.Units)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(tw, "Smobot\t%s (%s)\n", st.Host, st.State)
	_, _ = fmt.Fprintf(tw, "Grill\t%s\n", formatTemp(st.GrillTemp, u))
	_, _ = fmt.Fprintf(tw, "Setpoint\t%s\n", formatTemp(st.Setpoint, u))
	_, _ = fmt.Fprintf(tw, "Food 1\t%s\n", formatTemp(st.Food1Temp, u))
	_, _ = fmt.Fprintf(tw, "Food 2\t%s\n", formatTemp(st.Food2Temp, u))
	_, _ = fmt.Fprintf(tw, "Damper\t%s\n", formatDamper(st.DamperPercent))
	_, _ = fmt.Fprintf(tw, "Lid\t%s\n", formatLid(st.LidOpen))
	_, _ = fmt.Fprintf(tw, "Cook time\t%s\n", orDash(st.CookTime))
	return tw.Flush()
}

func formatDamper(percent *int) string {
	if percent == nil {
		return "-"
	}
	return fmt.Sprintf("%d%%", *percent)
}

func formatLid(open *bool) string {
	switch {
	case open == nil:
		return "-"
	case *open:
		return "open"
	}
	return "closed"
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
