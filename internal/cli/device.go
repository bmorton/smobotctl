package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/bmorton/smobotctl/internal/config"
	"github.com/bmorton/smobotctl/internal/smobot"
)

func envOutput() string { return os.Getenv("SMOBOTCTL_OUTPUT") }

// configPath returns the config file in effect.
func configPath(cmd *cli.Command) (string, error) {
	if p := cmd.String(flagConfig); p != "" {
		return p, nil
	}
	return config.DefaultPath()
}

func loadConfig(cmd *cli.Command) (*config.Config, string, error) {
	path, err := configPath(cmd)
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

// resolveTarget picks the device to talk to (--host, then --device, then the
// config's default device) and its unit (--units, then the device's entry,
// then the config-wide default, then Fahrenheit).
func resolveTarget(cmd *cli.Command) (*target, error) {
	host := cmd.String(flagHost)
	u := fahrenheit
	cfg, path, err := loadConfig(cmd)
	switch {
	case err != nil && host == "":
		return nil, err
	case err == nil:
		if cfg.Units != "" {
			u = parseUnitsOr(cfg.Units, u)
		}
		if host == "" {
			dev, err := configuredDevice(cmd, cfg, path)
			if err != nil {
				return nil, err
			}
			host = dev.Host
			u = parseUnitsOr(dev.Units, u)
		}
	}
	u = parseUnitsOr(cmd.String(flagUnits), u)
	client, err := smobot.NewClient(host, cmd.Duration(flagTimeout))
	if err != nil {
		return nil, usageErrorf("%v", err)
	}
	return &target{Client: client, units: u}, nil
}

func configuredDevice(cmd *cli.Command, cfg *config.Config, path string) (config.Device, error) {
	name := cmd.String(flagDevice)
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
