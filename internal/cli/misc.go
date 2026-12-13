package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl"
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

func skillCommand() *cli.Command {
	return &cli.Command{
		Name:   "skill",
		Usage:  "print or install the usage guide for AI agents",
		Action: groupAction,
		Commands: []*cli.Command{
			{
				Name:  "show",
				Usage: "print the agent skill (SKILL.md)",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "llms", Usage: "print the shorter llms.txt overview instead"},
				},
				Action: func(_ context.Context, cmd *cli.Command) error {
					doc := smobotctl.Skill
					if cmd.Bool("llms") {
						doc = smobotctl.LLMs
					}
					_, err := io.WriteString(cmd.Root().Writer, doc)
					return err
				},
			},
			{
				Name:  "install",
				Usage: "write the skill to a skills directory",
				Description: "Writes <dir>/smobotctl/SKILL.md, replacing any earlier copy. The default\n" +
					"directory is ~/.claude/skills (Claude Code's personal skills).",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "dir", Usage: "skills directory to install into"},
				},
				Action: func(_ context.Context, cmd *cli.Command) error {
					dir := cmd.String("dir")
					if dir == "" {
						home, err := os.UserHomeDir()
						if err != nil {
							return err
						}
						dir = filepath.Join(home, ".claude", "skills")
					}
					path := filepath.Join(dir, "smobotctl", "SKILL.md")
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						return err
					}
					if err := os.WriteFile(path, []byte(smobotctl.Skill), 0o644); err != nil {
						return err
					}
					return emit(cmd, map[string]string{"path": path}, func(w io.Writer) error {
						_, err := fmt.Fprintf(w, "installed %s\n", path)
						return err
					})
				},
			},
		},
	}
}
