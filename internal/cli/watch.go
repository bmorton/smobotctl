package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/smobot"
)

func watchCommand() *cli.Command {
	return &cli.Command{
		Name:  "watch",
		Usage: "poll the device and print a line per reading",
		Description: "Prints one reading per interval until interrupted or --count is reached.\n" +
			"With -o json each line is one compact JSON object (NDJSON) with the same\n" +
			"fields as `status`. A failed poll is reported on stderr and polling\n" +
			"continues; --max-failures consecutive failures end the watch.\n\n" +
			"--log also appends every reading to a file as NDJSON, whatever the\n" +
			"output format, for `smobotctl summary` to read during or after the cook.",
		Flags: []cli.Flag{
			&cli.DurationFlag{Name: "interval", Aliases: []string{"i"}, Usage: "time between polls", Value: 15 * time.Second},
			&cli.IntFlag{Name: "count", Aliases: []string{"n"}, Usage: "stop after this many readings (0 = until interrupted)"},
			&cli.StringFlag{Name: "log", Usage: "also append each reading to this file as NDJSON"},
			&cli.IntFlag{Name: "max-failures", Usage: "give up after this many consecutive failed polls (0 = never)", Value: 5},
		},
		Action: watch,
	}
}

func watch(ctx context.Context, cmd *cli.Command) error {
	interval := cmd.Duration("interval")
	if interval < time.Second {
		return usageErrorf("--interval must be at least 1s")
	}
	t, err := resolveTarget(cmd)
	if err != nil {
		return err
	}
	logFile, closeLog, err := openLog(cmd.String("log"))
	if err != nil {
		return err
	}
	defer closeLog()
	var (
		count    = cmd.Int("count")
		maxFails = cmd.Int("max-failures")
		seen     int
		failures int
	)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		st, err := t.status(ctx)
		switch {
		case ctx.Err() != nil:
			return nil
		case err != nil:
			failures++
			if maxFails > 0 && failures >= maxFails {
				return err
			}
			reportPollFailure(cmd, cmd.Root().ErrWriter, err)
		default:
			failures = 0
			seen++
			if err := writeReading(cmd, logFile, st); err != nil {
				return err
			}
			if count > 0 && seen >= count {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// openLog opens the --log file for appending. With no path it returns a nil
// writer and a no-op close.
func openLog(path string) (io.Writer, func(), error) {
	if path == "" {
		return nil, func() {}, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, usageErrorf("--log: %v", err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, usageErrorf("--log: %v", err)
	}
	return f, func() { _ = f.Close() }, nil
}

// writeReading prints a reading and, when logging, appends it to the log.
func writeReading(cmd *cli.Command, logFile io.Writer, st *smobot.Status) error {
	if logFile != nil {
		if err := json.NewEncoder(logFile).Encode(st); err != nil {
			return fmt.Errorf("write log: %w", err)
		}
	}
	if isJSON(cmd) {
		return json.NewEncoder(cmd.Root().Writer).Encode(st)
	}
	_, err := fmt.Fprintln(cmd.Root().Writer, watchLine(st))
	return err
}

func reportPollFailure(cmd *cli.Command, w io.Writer, err error) {
	if isJSON(cmd) {
		ce := classify(context.Background(), err)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": ce.code, "message": err.Error()}})
		return
	}
	_, _ = fmt.Fprintf(w, "smobotctl: %v (retrying)\n", err)
}

func watchLine(st *smobot.Status) string {
	u := unit(st.Units)
	return fmt.Sprintf("%s  %-8s  grill %-6s set %-6s food1 %-6s food2 %-6s damper %-4s lid %s",
		st.Timestamp.Local().Format("15:04:05"), st.State,
		formatTemp(st.GrillTemp, u), formatTemp(st.Setpoint, u),
		formatTemp(st.Food1Temp, u), formatTemp(st.Food2Temp, u),
		formatDamper(st.DamperPercent), formatLid(st.LidOpen))
}
