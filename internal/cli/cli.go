// Package cli defines the smobotctl command tree.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/smobot"
)

// Build identifies the binary.
type Build struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

// Exit codes. They are part of the CLI's contract with scripts and agents;
// keep them in sync with the skill and llms.txt.
const (
	ExitOK          = 0
	ExitError       = 1 // anything not covered below
	ExitUsage       = 2 // bad flags or arguments
	ExitUnreachable = 3 // the device did not answer
	ExitNoDevice    = 4 // no device selected, or the config is unusable
	ExitRejected    = 5 // the device answered but refused, or did not apply a change
	ExitDeadline    = 6 // `wait --deadline` passed before the condition held
	ExitInterrupted = 130
)

const (
	flagHost    = "host"
	flagDevice  = "device"
	flagConfig  = "config"
	flagOutput  = "output"
	flagUnits   = "units"
	flagTimeout = "timeout"

	outputText = "text"
	outputJSON = "json"
)

// cliError carries the exit code and machine-readable code for a failure.
type cliError struct {
	exit int
	code string
	err  error
	hint string
}

func (e *cliError) Error() string { return e.err.Error() }
func (e *cliError) Unwrap() error { return e.err }

func usageErrorf(format string, a ...any) error {
	return &cliError{exit: ExitUsage, code: "usage", err: fmt.Errorf(format, a...)}
}

// groupAction is the action of a command that only groups subcommands: bare,
// it prints help; with an argument that is not a subcommand, it is a usage
// error rather than urfave's "no help topic".
func groupAction(_ context.Context, cmd *cli.Command) error {
	if cmd.NArg() > 0 {
		return usageErrorf("unknown command %q for %q; see `%s --help`", cmd.Args().First(), cmd.FullName(), cmd.FullName())
	}
	if cmd.Root() == cmd {
		return cli.ShowRootCommandHelp(cmd)
	}
	return cli.ShowSubcommandHelp(cmd)
}

// New builds the root command writing to stdout and stderr.
func New(build Build, stdout, stderr io.Writer) *cli.Command {
	return &cli.Command{
		Action:  groupAction,
		Name:    "smobotctl",
		Usage:   "monitor and control a Smobot grill controller over the local network",
		Version: build.Version,
		Description: "smobotctl talks to the HTTP API a Smobot serves on your LAN; no cloud\n" +
			"account is involved. Point it at a device with --host (or SMOBOT_HOST), or\n" +
			"save one with `smobotctl discover --save` or `smobotctl config add`.\n\n" +
			"Every command accepts -o json for stable, machine-readable output.\n" +
			"Agents: run `smobotctl skill show` for a usage guide.",
		Writer:                stdout,
		ErrWriter:             stderr,
		EnableShellCompletion: true,
		Suggest:               true,
		// Errors are rendered and mapped to exit codes by Run.
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		OnUsageError: func(_ context.Context, _ *cli.Command, err error, _ bool) error {
			return &cliError{exit: ExitUsage, code: "usage", err: err}
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    flagHost,
				Aliases: []string{"H"},
				Usage:   "IP or hostname of the Smobot (overrides --device and the config file)",
				Sources: cli.EnvVars("SMOBOT_HOST"),
			},
			&cli.StringFlag{
				Name:    flagDevice,
				Aliases: []string{"d"},
				Usage:   "name of a device saved in the config file",
				Sources: cli.EnvVars("SMOBOT_DEVICE"),
			},
			&cli.StringFlag{
				Name: flagConfig,
				Usage: "path to the config file (default: smobotctl.yaml here or in a directory above,\n" +
					"else the user config dir; see `config path`)",
				Sources: cli.EnvVars("SMOBOTCTL_CONFIG"),
			},
			&cli.StringFlag{
				Name:    flagOutput,
				Aliases: []string{"o"},
				Usage:   "output format: text or json",
				Value:   outputText,
				Sources: cli.EnvVars("SMOBOTCTL_OUTPUT"),
				Validator: func(v string) error {
					// An exported-but-empty SMOBOTCTL_OUTPUT means the default.
					if v != "" && v != outputText && v != outputJSON {
						return fmt.Errorf("must be %q or %q", outputText, outputJSON)
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:    flagUnits,
				Aliases: []string{"u"},
				Usage:   "unit the device is set to, f or c; it cannot be detected (default: config, else f)",
				Sources: cli.EnvVars("SMOBOTCTL_UNITS"),
				Validator: func(v string) error {
					if v == "" {
						return nil
					}
					_, err := parseUnits(v)
					return err
				},
			},
			&cli.DurationFlag{
				Name:    flagTimeout,
				Usage:   "per-request timeout; the device can take many seconds to answer",
				Value:   smobot.DefaultTimeout,
				Sources: cli.EnvVars("SMOBOTCTL_TIMEOUT"),
			},
		},
		Commands: []*cli.Command{
			statusCommand(),
			watchCommand(),
			waitCommand(),
			summaryCommand(),
			setpointCommand(),
			discoverCommand(),
			wifiCommand(),
			configCommand(),
			initCommand(),
			rawCommand(),
			simulateCommand(),
			skillCommand(),
			mcpCommand(build),
			serveCommand(),
			versionCommand(build),
			docsCommand(),
		},
	}
}

// Run executes the CLI and returns the process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer, build Build) int {
	root := New(build, stdout, stderr)
	err := root.Run(ctx, args)
	if err == nil {
		return ExitOK
	}
	ce := classify(ctx, err)
	if wantsJSON(args) {
		payload := map[string]any{"code": ce.code, "message": ce.Error()}
		if ce.hint != "" {
			payload["hint"] = ce.hint
		}
		_ = json.NewEncoder(stderr).Encode(map[string]any{"error": payload})
	} else {
		_, _ = fmt.Fprintf(stderr, "smobotctl: %s\n", ce.Error())
		if ce.hint != "" {
			_, _ = fmt.Fprintf(stderr, "hint: %s\n", ce.hint)
		}
	}
	return ce.exit
}

// classify maps any error to a cliError.
func classify(ctx context.Context, err error) *cliError {
	var ce *cliError
	if errors.As(err, &ce) {
		return ce
	}
	var httpErr *smobot.HTTPError
	switch {
	case ctx.Err() != nil && errors.Is(err, context.Canceled):
		return &cliError{exit: ExitInterrupted, code: "interrupted", err: errors.New("interrupted")}
	case errors.Is(err, smobot.ErrUnreachable):
		return &cliError{
			exit: ExitUnreachable, code: "unreachable", err: err,
			hint: "check the device is powered and on this network; `smobotctl discover` finds its address",
		}
	case errors.As(err, &httpErr):
		return &cliError{exit: ExitRejected, code: "rejected", err: err}
	}
	return &cliError{exit: ExitError, code: "error", err: err}
}

// wantsJSON reports whether the arguments (or environment, via the parsed
// flag) ask for JSON. It reads args directly because a failure may happen
// before flags are parsed.
func wantsJSON(args []string) bool {
	for i, a := range args {
		switch a {
		case "--":
			return false
		case "-o", "--output", "-output":
			return i+1 < len(args) && args[i+1] == outputJSON
		case "-o=json", "--output=json", "-output=json":
			return true
		}
	}
	return envOutput() == outputJSON
}

func isJSON(cmd *cli.Command) bool { return cmd.String(flagOutput) == outputJSON }

// emit writes v as indented JSON in JSON mode, otherwise calls text.
func emit(cmd *cli.Command, v any, text func(w io.Writer) error) error {
	w := cmd.Root().Writer
	if isJSON(cmd) {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}
	return text(w)
}
