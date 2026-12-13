package cli

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl"
)

// defaultSkill is the skill `skill show` prints when none is named.
const defaultSkill = "smobotctl"

// skillInfo describes one embedded skill.
type skillInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Files       []string `json:"files"`
}

func skillCommand() *cli.Command {
	return &cli.Command{
		Name:  "skill",
		Usage: "print or install the guides for AI agents",
		Description: "smobotctl ships its agent skills inside the binary, so they always match\n" +
			"the installed version: `smobotctl` (driving this CLI) and `bbq-cooking`\n" +
			"(temperatures, timing, and fire management for the cook itself).",
		Action: groupAction,
		Commands: []*cli.Command{
			{
				Name:   "list",
				Usage:  "list the skills in this binary and their files",
				Action: skillList,
			},
			{
				Name:      "show",
				Usage:     "print a skill's SKILL.md, or one of its reference files",
				ArgsUsage: "[skill]",
				Description: "Prints the `smobotctl` skill unless another is named. A skill's SKILL.md\n" +
					"links to reference files by relative path; print one with --file, e.g.\n" +
					"`smobotctl skill show bbq-cooking --file references/beef.md`.",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "file", Usage: "print this file from the skill instead of SKILL.md"},
					&cli.BoolFlag{Name: "llms", Usage: "print the llms.txt overview instead"},
				},
				Action: skillShow,
			},
			{
				Name:      "install",
				Usage:     "write skills to a skills directory",
				ArgsUsage: "[skill...]",
				Description: "Writes each skill to <dir>/<skill>/, replacing files from an earlier\n" +
					"install. With no names, installs every skill. The default directory is\n" +
					"~/.claude/skills (Claude Code's personal skills).",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "dir", Usage: "skills directory to install into"},
				},
				Action: skillInstall,
			},
		},
	}
}

// skills lists the embedded skills, sorted by name.
func skills() ([]skillInfo, error) {
	entries, err := fs.ReadDir(smobotctl.Skills, "skills")
	if err != nil {
		return nil, err
	}
	var out []skillInfo
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		info := skillInfo{Name: e.Name()}
		root := path.Join("skills", e.Name())
		err := fs.WalkDir(smobotctl.Skills, root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			info.Files = append(info.Files, strings.TrimPrefix(p, root+"/"))
			return nil
		})
		if err != nil {
			return nil, err
		}
		if md, err := fs.ReadFile(smobotctl.Skills, path.Join(root, "SKILL.md")); err == nil {
			info.Description = frontmatterField(string(md), "description")
		}
		out = append(out, info)
	}
	return out, nil
}

// frontmatterField returns a single-line field from a SKILL.md's YAML
// frontmatter.
func frontmatterField(md, key string) string {
	body, ok := strings.CutPrefix(md, "---\n")
	if !ok {
		return ""
	}
	front, _, _ := strings.Cut(body, "\n---")
	for line := range strings.SplitSeq(front, "\n") {
		if v, ok := strings.CutPrefix(line, key+":"); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func findSkill(name string) (skillInfo, error) {
	all, err := skills()
	if err != nil {
		return skillInfo{}, err
	}
	names := make([]string, len(all))
	for i, s := range all {
		if s.Name == name {
			return s, nil
		}
		names[i] = s.Name
	}
	return skillInfo{}, usageErrorf("no skill named %q (have: %s)", name, strings.Join(names, ", "))
}

func skillList(_ context.Context, cmd *cli.Command) error {
	all, err := skills()
	if err != nil {
		return err
	}
	return emit(cmd, map[string]any{"skills": all}, func(w io.Writer) error {
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "SKILL\tFILES\tDESCRIPTION")
		for _, s := range all {
			desc := s.Description
			if len(desc) > 90 {
				desc = desc[:87] + "..."
			}
			_, _ = fmt.Fprintf(tw, "%s\t%d\t%s\n", s.Name, len(s.Files), desc)
		}
		return tw.Flush()
	})
}

func skillShow(_ context.Context, cmd *cli.Command) error {
	w := cmd.Root().Writer
	if cmd.Bool("llms") {
		_, err := io.WriteString(w, smobotctl.LLMs)
		return err
	}
	if cmd.NArg() > 1 {
		return usageErrorf("skill show takes at most one skill name")
	}
	name := defaultSkill
	if cmd.NArg() == 1 {
		name = cmd.Args().First()
	}
	skill, err := findSkill(name)
	if err != nil {
		return err
	}
	file := "SKILL.md"
	if f := cmd.String("file"); f != "" {
		file = path.Clean(f)
	}
	data, err := fs.ReadFile(smobotctl.Skills, path.Join("skills", skill.Name, file))
	if err != nil {
		return usageErrorf("skill %q has no file %q (have: %s)", skill.Name, file, strings.Join(skill.Files, ", "))
	}
	_, err = w.Write(data)
	return err
}

func skillInstall(_ context.Context, cmd *cli.Command) error {
	var chosen []skillInfo
	if cmd.NArg() == 0 {
		all, err := skills()
		if err != nil {
			return err
		}
		chosen = all
	}
	for _, name := range cmd.Args().Slice() {
		skill, err := findSkill(name)
		if err != nil {
			return err
		}
		chosen = append(chosen, skill)
	}
	dir := cmd.String("dir")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, ".claude", "skills")
	}
	installed, err := installSkills(dir, chosen)
	if err != nil {
		return err
	}
	return emit(cmd, map[string]any{"installed": installed}, func(w io.Writer) error {
		for _, dest := range installed {
			if _, err := fmt.Fprintf(w, "installed %s\n", dest); err != nil {
				return err
			}
		}
		return nil
	})
}

// installSkills writes each skill to dir/<skill>/, replacing files from an
// earlier install, and returns the directories written.
func installSkills(dir string, chosen []skillInfo) ([]string, error) {
	installed := make([]string, 0, len(chosen))
	for _, skill := range chosen {
		dest := filepath.Join(dir, skill.Name)
		for _, file := range skill.Files {
			data, err := fs.ReadFile(smobotctl.Skills, path.Join("skills", skill.Name, file))
			if err != nil {
				return nil, err
			}
			target := filepath.Join(dest, filepath.FromSlash(file))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(target, data, 0o644); err != nil {
				return nil, err
			}
		}
		installed = append(installed, dest)
	}
	return installed, nil
}
