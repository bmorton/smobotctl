package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/config"
	"github.com/bmorton/smobotctl/internal/smobot"
)

func envOutput() string { return os.Getenv("SMOBOTCTL_OUTPUT") }

// configPath returns the config file in effect.
func configPath(cmd *cli.Command) (string, error) {
	return configPathOr(cmd.String(flagConfig))
}

// configPathOr resolves the config file: the one named, else the nearest
// smobotctl.yaml in the working directory or above it, else the user's.
func configPathOr(path string) (string, error) {
	if path != "" {
		return path, nil
	}
	if wd, err := os.Getwd(); err == nil {
		if project, ok := config.FindProject(wd); ok {
			return project, nil
		}
	}
	return config.DefaultPath()
}

func loadConfig(cmd *cli.Command) (*config.Config, string, error) {
	return loadConfigAt(cmd.String(flagConfig))
}

func loadConfigAt(flagPath string) (*config.Config, string, error) {
	path, err := configPathOr(flagPath)
	if err != nil {
		return nil, "", &cliError{exit: ExitNoDevice, code: "config", err: err}
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, "", &cliError{exit: ExitNoDevice, code: "config", err: err}
	}
	return cfg, path, nil
}

// target is the device a command acts on.
type target struct {
	*smobot.Client
	// units is the unit the device is assumed to report and accept.
	units unit
}

// status reads the device and stamps the reading with the assumed unit.
func (t *target) status(ctx context.Context) (*smobot.Status, error) {
	st, err := t.Status(ctx)
	if err != nil {
		return nil, err
	}
	st.Units = string(t.units)
	return st, nil
}

// selection is what the global flags (or an MCP tool's arguments) say about
// which device to use.
type selection struct {
	host, device, config, units string
	timeout                     time.Duration
}

func selectionFrom(cmd *cli.Command) selection {
	return selection{
		host: cmd.String(flagHost), device: cmd.String(flagDevice), config: cmd.String(flagConfig),
		units: cmd.String(flagUnits), timeout: cmd.Duration(flagTimeout),
	}
}

func resolveTarget(cmd *cli.Command) (*target, error) { return selectionFrom(cmd).target() }

// target picks the device to talk to (host, then named device, then the
// config's default device) and its unit (explicit, then the device's entry,
// then the config-wide default, then Fahrenheit).
func (sel selection) target() (*target, error) {
	host := sel.host
	u := fahrenheit
	cfg, path, err := loadConfigAt(sel.config)
	switch {
	case err != nil && host == "":
		return nil, err
	case err == nil:
		if cfg.Units != "" {
			u = parseUnitsOr(cfg.Units, u)
		}
		if host == "" {
			dev, err := configuredDevice(sel.device, cfg, path)
			if err != nil {
				return nil, err
			}
			host = dev.Host
			u = parseUnitsOr(dev.Units, u)
		}
	}
	u = parseUnitsOr(sel.units, u)
	client, err := smobot.NewClient(host, sel.timeout)
	if err != nil {
		return nil, usageErrorf("%v", err)
	}
	return &target{Client: client, units: u}, nil
}

func configuredDevice(name string, cfg *config.Config, path string) (config.Device, error) {
	if name == "" {
		var ok bool
		if name, ok = cfg.DefaultDevice(); !ok {
			msg := "no device selected"
			if len(cfg.Devices) > 1 {
				msg = "several devices are configured and none is the default (have: " +
					strings.Join(cfg.Names(), ", ") + ")"
			}
			return config.Device{}, &cliError{
				exit: ExitNoDevice, code: "no_device", err: errors.New(msg),
				hint: "pass --host <ip>, set SMOBOT_HOST, or run `smobotctl discover --save`",
			}
		}
	}
	dev, ok := cfg.Devices[name]
	if !ok {
		return config.Device{}, &cliError{
			exit: ExitNoDevice, code: "no_device",
			err:  fmt.Errorf("device %q is not in %s", name, path),
			hint: "`smobotctl config list` shows the saved devices",
		}
	}
	return dev, nil
}
