package cli

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/config"
	"github.com/bmorton/smobotctl/internal/smobot"
)

//go:embed templates/project
var projectTemplates embed.FS

// projectFiles maps each template to where `init` writes it. These are the
// user's files once written: init never replaces one without --force.
var projectFiles = []struct{ src, dest string }{
	{"README.md", "README.md"},
	{"AGENTS.md", "AGENTS.md"},
	{"CLAUDE.md", "CLAUDE.md"},
	{"mcp.json", ".mcp.json"},
	{"preferences.md", "notes/preferences.md"},
	{"recipes.md", "recipes/README.md"},
	{"cooks.md", "cooks/README.md"},
}

// projectSkillsDir is where init puts the skills, relative to the
// repository: Claude Code's project skills directory.
const projectSkillsDir = ".claude/skills"

type initResult struct {
	Dir     string   `json:"dir"`
	Config  string   `json:"config"`
	Created []string `json:"created"`
	Skipped []string `json:"skipped"`
	Skills  []string `json:"skills"`
}

func initCommand() *cli.Command {
	return &cli.Command{
		Name:      "init",
		Usage:     "set up a directory to keep settings, recipes, and cook records in, for work with an agent",
		ArgsUsage: "[dir]",
		Description: "Writes a cooking repository into dir (default: the working directory):\n\n" +
			"   smobotctl.yaml          the Smobot's address and unit, used by every command run\n" +
			"                           in the directory or below it\n" +
			"   AGENTS.md, CLAUDE.md    how an AI agent should work there\n" +
			"   .claude/skills/         the smobotctl and bbq-cooking guides\n" +
			"   .mcp.json               offers `smobotctl mcp` to agents that use MCP tools\n" +
			"   notes/preferences.md    the grill and how the household likes things done\n" +
			"   recipes/, cooks/        recipes, and a directory per cook\n\n" +
			"smobotctl.yaml starts from the devices already saved in the config in effect, plus the\n" +
			"one given with --host. Files that exist are left alone, so it is safe to run again:\n" +
			"that refreshes the guides after an upgrade and changes nothing else.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "name", Value: "grill", Usage: "name to save the --host device under"},
			&cli.BoolFlag{Name: "force", Usage: "replace files that exist (never smobotctl.yaml)"},
			&cli.BoolFlag{Name: "no-skills", Usage: "do not write the guides to .claude/skills"},
		},
		Action: initAction,
	}
}

func initAction(_ context.Context, cmd *cli.Command) error {
	if cmd.NArg() > 1 {
		return usageErrorf("init takes at most one directory")
	}
	dir := "."
	if cmd.NArg() == 1 {
		dir = cmd.Args().First()
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	res := initResult{Dir: dir, Config: filepath.Join(dir, config.ProjectFile), Created: []string{}, Skipped: []string{}}

	if err := initConfig(cmd, &res); err != nil {
		return err
	}
	for _, f := range projectFiles {
		data, err := fs.ReadFile(projectTemplates, "templates/project/"+f.src)
		if err != nil {
			return err
		}
		if err := writeProjectFile(&res, f.dest, data, cmd.Bool("force")); err != nil {
			return err
		}
	}
	if !cmd.Bool("no-skills") {
		all, err := skills()
		if err != nil {
			return err
		}
		if res.Skills, err = installSkills(filepath.Join(dir, filepath.FromSlash(projectSkillsDir)), all); err != nil {
			return err
		}
	}
	return emit(cmd, res, func(w io.Writer) error { return printInit(w, &res) })
}

// initConfig writes the repository's smobotctl.yaml unless there is one,
// seeded from the config in effect and the device named with --host.
func initConfig(cmd *cli.Command, res *initResult) error {
	if _, err := os.Stat(res.Config); err == nil {
		res.Skipped = append(res.Skipped, config.ProjectFile)
		return nil
	}
	cfg, _, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	if host := cmd.String(flagHost); host != "" {
		if _, err := smobot.NewClient(host, 0); err != nil {
			return usageErrorf("%v", err)
		}
		name := cmd.String("name")
		cfg.Devices[name] = config.Device{Host: host, Units: cmd.String(flagUnits)}
		cfg.Default = name
	} else if u := cmd.String(flagUnits); u != "" {
		cfg.Units = u
	}
	if err := cfg.Save(res.Config); err != nil {
		return &cliError{exit: ExitNoDevice, code: "config", err: err}
	}
	res.Created = append(res.Created, config.ProjectFile)
	return nil
}

// writeProjectFile writes one of the user's files, unless it is there
// already and force is not set.
func writeProjectFile(res *initResult, rel string, data []byte, force bool) error {
	target := filepath.Join(res.Dir, filepath.FromSlash(rel))
	if _, err := os.Stat(target); err == nil && !force {
		res.Skipped = append(res.Skipped, rel)
		return nil
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return err
	}
	res.Created = append(res.Created, rel)
	return nil
}

func printInit(w io.Writer, res *initResult) error {
	for _, f := range res.Created {
		_, _ = fmt.Fprintf(w, "wrote    %s\n", f)
	}
	for _, f := range res.Skipped {
		_, _ = fmt.Fprintf(w, "kept     %s\n", f)
	}
	if len(res.Skills) > 0 {
		_, _ = fmt.Fprintf(w, "guides   %s/ (%d skills)\n", projectSkillsDir, len(res.Skills))
	}
	cfg, err := config.Load(res.Config)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "\n%s is ready.\n", res.Dir)
	if len(cfg.Devices) == 0 {
		_, _ = fmt.Fprintln(w, "No Smobot is saved yet: run `smobotctl discover --save` there.")
	}
	_, err = fmt.Fprintln(w, "Fill in notes/preferences.md, then start an agent in that directory.")
	return err
}
