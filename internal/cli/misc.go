package cli

import (
	"context"
	"fmt"
	"io"

	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"
)

func versionCommand(build Build) *cli.Command {
	return &cli.Command{
		Name:  "version",
		Usage: "print version information",
		Action: func(_ context.Context, cmd *cli.Command) error {
			return emit(cmd, build, func(w io.Writer) error {
				_, err := fmt.Fprintf(w, "smobotctl %s (commit %s, built %s)\n", build.Version, build.Commit, build.Date)
				return err
			})
		},
	}
}

// docsCommand renders the command reference committed at docs/reference.md.
func docsCommand() *cli.Command {
	return &cli.Command{
		Name:   "docs",
		Usage:  "print the command reference as Markdown",
		Hidden: true,
		Action: func(_ context.Context, cmd *cli.Command) error {
			md, err := docs.ToMarkdown(cmd.Root())
			if err != nil {
				return err
			}
			_, err = io.WriteString(cmd.Root().Writer, md)
			return err
		},
	}
}
