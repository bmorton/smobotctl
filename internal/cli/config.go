package cli

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/config"
	"github.com/bmorton/smobotctl/internal/smobot"
)

type configView struct {
	Path    string                   `json:"path"`
	Default string                   `json:"default"`
	Units   string                   `json:"units"`
	Devices map[string]config.Device `json:"devices"`
}

func configCommand() *cli.Command {
	return &cli.Command{
		Name:   "config",
		Usage:  "manage saved devices and preferences",
		Action: groupAction,
		Description: "The config file holds named devices, which one is the default, and the\n" +
			"temperature unit each is set to. It is optional: --host or SMOBOT_HOST is enough to use\n" +
			"every other command.\n\n" +
			"A file named smobotctl.yaml in the working directory, or in a directory above it, is\n" +
			"used in place of the user's config, so a repository of cooking notes can carry its own\n" +
			"settings (see `smobotctl init`). `config path` prints the file in effect.",
		Commands: []*cli.Command{
			{
				Name:    "list",
				Aliases: []string{"show"},
				Usage:   "show the saved devices and preferences",
				Action:  configList,
			},
			{
				Name:  "path",
				Usage: "print the config file location",
				Action: func(_ context.Context, cmd *cli.Command) error {
					path, err := configPath(cmd)
					if err != nil {
						return err
					}
					return emit(cmd, map[string]string{"path": path}, func(w io.Writer) error {
						_, err := fmt.Fprintln(w, path)
						return err
					})
				},
			},
			{
				Name:      "add",
				Usage:     "save a device under a name",
				ArgsUsage: "<name> <host>",
				Description: "Saves or updates a device. The first device saved becomes the default.\n" +
					"The host is an IP or hostname, optionally with a port. Pass the global\n" +
					"--units flag (`smobotctl --units c config add ...`) to record that the\n" +
					"device is set to Celsius.",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "default", Usage: "make this the default device"},
				},
				Action: configAdd,
			},
			{
				Name:      "remove",
				Aliases:   []string{"rm"},
				Usage:     "forget a saved device",
				ArgsUsage: "<name>",
				Action:    configRemove,
			},
			{
				Name:      "use",
				Usage:     "choose the default device",
				ArgsUsage: "<name>",
				Action:    configUse,
			},
			{
				Name:      "units",
				Usage:     "set the unit assumed for devices that do not record their own",
				ArgsUsage: "<f|c>",
				Action:    configUnits,
			},
		},
	}
}

func viewOf(cfg *config.Config, path string) configView {
	def, _ := cfg.DefaultDevice()
	u := cfg.Units
	if u == "" {
		u = string(fahrenheit)
	}
	return configView{Path: path, Default: def, Units: u, Devices: cfg.Devices}
}

func configList(_ context.Context, cmd *cli.Command) error {
	cfg, path, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	view := viewOf(cfg, path)
	return emit(cmd, view, func(w io.Writer) error {
		_, _ = fmt.Fprintf(w, "config: %s\nunits:  %s\n", view.Path, view.Units)
		if len(cfg.Devices) == 0 {
			_, err := fmt.Fprintln(w,
				"no devices saved; run `smobotctl discover --save` or `smobotctl config add <name> <host>`")
			return err
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "\nNAME\tHOST\tUNITS\tDEFAULT")
		for _, name := range cfg.Names() {
			mark := ""
			if name == view.Default {
				mark = "*"
			}
			dev := cfg.Devices[name]
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", name, dev.Host, parseUnitsOr(dev.Units, unit(view.Units)), mark)
		}
		return tw.Flush()
	})
}

// mutateConfig loads the config, applies fn, saves it, and prints the result.
func mutateConfig(cmd *cli.Command, fn func(cfg *config.Config) (string, error)) error {
	cfg, path, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	msg, err := fn(cfg)
	if err != nil {
		return err
	}
	if err := cfg.Save(path); err != nil {
		return &cliError{exit: ExitNoDevice, code: "config", err: err}
	}
	return emit(cmd, viewOf(cfg, path), func(w io.Writer) error {
		_, err := fmt.Fprintln(w, msg)
		return err
	})
}

func configAdd(_ context.Context, cmd *cli.Command) error {
	if cmd.NArg() != 2 {
		return usageErrorf("config add takes a name and a host, e.g. `smobotctl config add patio 192.168.1.50`")
	}
	name, host := cmd.Args().Get(0), cmd.Args().Get(1)
	if _, err := smobot.NewClient(host, 0); err != nil {
		return usageErrorf("%v", err)
	}
	return mutateConfig(cmd, func(cfg *config.Config) (string, error) {
		cfg.Devices[name] = config.Device{Host: host, Units: cmd.String(flagUnits)}
		if cmd.Bool("default") || len(cfg.Devices) == 1 {
			cfg.Default = name
		}
		return fmt.Sprintf("saved %s (%s)", name, host), nil
	})
}

func knownDevice(cfg *config.Config, name string) error {
	if _, ok := cfg.Devices[name]; !ok {
		return &cliError{exit: ExitNoDevice, code: "no_device", err: fmt.Errorf("no saved device named %q", name)}
	}
	return nil
}

func configRemove(_ context.Context, cmd *cli.Command) error {
	if cmd.NArg() != 1 {
		return usageErrorf("config remove takes one device name")
	}
	name := cmd.Args().First()
	return mutateConfig(cmd, func(cfg *config.Config) (string, error) {
		if err := knownDevice(cfg, name); err != nil {
			return "", err
		}
		delete(cfg.Devices, name)
		if cfg.Default == name {
			cfg.Default = ""
		}
		return "removed " + name, nil
	})
}

func configUse(_ context.Context, cmd *cli.Command) error {
	if cmd.NArg() != 1 {
		return usageErrorf("config use takes one device name")
	}
	name := cmd.Args().First()
	return mutateConfig(cmd, func(cfg *config.Config) (string, error) {
		if err := knownDevice(cfg, name); err != nil {
			return "", err
		}
		cfg.Default = name
		return "default device is now " + name, nil
	})
}

func configUnits(_ context.Context, cmd *cli.Command) error {
	if cmd.NArg() != 1 {
		return usageErrorf("config units takes f or c")
	}
	u, err := parseUnits(cmd.Args().First())
	if err != nil {
		return usageErrorf("%v", err)
	}
	return mutateConfig(cmd, func(cfg *config.Config) (string, error) {
		cfg.Units = string(u)
		return "default unit is now " + string(u), nil
	})
}
