// Package config reads and writes the smobotctl config file: named devices,
// which one is the default, and what temperature unit they are set to.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"go.yaml.in/yaml/v3"
)

// Config is the on-disk configuration.
type Config struct {
	// Default is the name of the device used when none is given.
	Default string `yaml:"default,omitempty" json:"default,omitempty"`
	// Units is the temperature unit devices are assumed to be set to when
	// they do not say otherwise: "f" or "c".
	Units   string            `yaml:"units,omitempty" json:"units,omitempty"`
	Devices map[string]Device `yaml:"devices,omitempty" json:"devices"`
}

// Device is one Smobot on the local network.
type Device struct {
	Host string `yaml:"host" json:"host"`
	// Units is the temperature unit this device is set to ("f" or "c"). The
	// device's API reports bare numbers, so this cannot be detected.
	Units string `yaml:"units,omitempty" json:"units,omitempty"`
}

// DefaultPath returns the config file location: $XDG_CONFIG_HOME (or the
// platform equivalent) /smobotctl/config.yaml.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config directory: %w", err)
	}
	return filepath.Join(dir, "smobotctl", "config.yaml"), nil
}

// ProjectFile is the name of a config file kept in a directory of its own,
// such as a repository of cooking notes. Commands run in that directory or
// below it use it in place of the user's config.
const ProjectFile = "smobotctl.yaml"

// FindProject returns the nearest ProjectFile in dir or a directory above it.
func FindProject(dir string) (string, bool) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	for {
		path := filepath.Join(dir, ProjectFile)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// Load reads the config at path. A missing file is an empty config.
func Load(path string) (*Config, error) {
	cfg := &Config{Devices: map[string]Device{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if cfg.Devices == nil {
		cfg.Devices = map[string]Device{}
	}
	return cfg, nil
}

// Save writes the config to path, creating its directory.
func (c *Config) Save(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// Names returns the configured device names, sorted.
func (c *Config) Names() []string {
	names := make([]string, 0, len(c.Devices))
	for name := range c.Devices {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// DefaultDevice returns the name of the device to use when none is named:
// the configured default, or the only device there is.
func (c *Config) DefaultDevice() (string, bool) {
	if _, ok := c.Devices[c.Default]; ok {
		return c.Default, true
	}
	if len(c.Devices) == 1 {
		for name := range c.Devices {
			return name, true
		}
	}
	return "", false
}
