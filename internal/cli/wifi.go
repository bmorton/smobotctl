package cli

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/smobot"
)

// wifiResult is the network state, with the scan list only on request.
type wifiResult struct {
	*smobot.Network
	Networks []smobot.AccessPoint `json:"networks,omitempty"`
}

func wifiCommand() *cli.Command {
	return &cli.Command{
		Name:  "wifi",
		Usage: "show the Wi-Fi network the device is on and its signal strength",
		Description: "Read-only. A weak signal (below about -75 dBm) is the usual reason a\n" +
			"Smobot is slow or drops out. The figures come from the device's last\n" +
			"scan, which may be hours old; smobotctl never asks it to rescan or\n" +
			"rejoin, because that can take it off the network.",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "networks", Usage: "also list every network the device saw in its last scan"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			t, err := resolveTarget(cmd)
			if err != nil {
				return err
			}
			n, err := t.Network(ctx)
			if err != nil {
				return err
			}
			res := wifiResult{Network: n}
			if cmd.Bool("networks") {
				res.Networks = n.Available
			}
			return emit(cmd, res, func(w io.Writer) error { return writeWifi(w, res) })
		},
	}
}

func writeWifi(w io.Writer, res wifiResult) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	state := "not connected"
	if res.Connected {
		state = "connected"
	}
	_, _ = fmt.Fprintf(tw, "Smobot\t%s (%s)\n", res.Host, state)
	_, _ = fmt.Fprintf(tw, "Network\t%s\n", orDash(res.SSID))
	signal := "-"
	if res.SignalDBM != nil {
		signal = fmt.Sprintf("%d dBm (%s)", *res.SignalDBM, signalQuality(*res.SignalDBM))
	}
	_, _ = fmt.Fprintf(tw, "Signal\t%s\n", signal)
	_, _ = fmt.Fprintf(tw, "Security\t%s\n", orDash(res.Encryption))
	if err := tw.Flush(); err != nil {
		return err
	}
	if len(res.Networks) == 0 {
		return nil
	}
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "\nNETWORK\tSIGNAL\tSECURITY")
	for _, ap := range res.Networks {
		_, _ = fmt.Fprintf(tw, "%s\t%d dBm\t%s\n", ap.SSID, ap.SignalDBM, ap.Encryption)
	}
	return tw.Flush()
}

// signalQuality labels a signal strength using the same bands as the
// device's own Wi-Fi page.
func signalQuality(dbm int) string {
	switch {
	case dbm <= -80:
		return "weak"
	case dbm <= -65:
		return "fair"
	case dbm < -50:
		return "good"
	}
	return "excellent"
}
