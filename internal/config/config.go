// Package config reads the user configuration from
// $XDG_CONFIG_HOME/lazyocto/config.yml (default ~/.config/lazyocto).
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Pager is an external program that shows a diff.
type Pager struct {
	// Command runs through sh. The diff comes on stdin, or as a temporary
	// file when the command contains {file}.
	Command string `yaml:"command"`
	// Interactive pagers take over the terminal (hunk, less). The others
	// print to stdout and their output shows in the detail pane (delta).
	Interactive bool `yaml:"interactive"`
}

// Editor edits pull request and issue descriptions.
type Editor struct {
	// Command runs through sh with {file} replaced by a temporary Markdown
	// file; without {file} the path is appended. Empty means the editor gh
	// uses (see ext.DefaultEditor).
	Command string `yaml:"command"`
	// Suspend hands the terminal to the editor (vim, micro, nano). Editors
	// with their own window (zed --wait, code --wait) run with the UI
	// still on screen. Defaults to true.
	Suspend *bool `yaml:"suspend"`
}

// Config is the whole configuration file.
type Config struct {
	Diff struct {
		Pagers []Pager `yaml:"pagers"`
	} `yaml:"diff"`
	Editor Editor `yaml:"editor"`
}

// Path returns where the configuration file lives.
func Path() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "lazyocto", "config.yml"), nil
}

// Load reads the configuration file. A missing file gives the defaults.
func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Config{}, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return withDefaults(Config{}), nil
	}
	if err != nil {
		return Config{}, err
	}
	cfg, err := Parse(b)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// Parse parses configuration YAML and fills in the defaults.
func Parse(b []byte) (Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return Config{}, err
	}
	for i, p := range cfg.Diff.Pagers {
		if p.Command == "" {
			return Config{}, fmt.Errorf("diff.pagers[%d]: command is empty", i)
		}
	}
	return withDefaults(cfg), nil
}

// withDefaults uses Hunk when no pager is configured and it is installed.
// The built-in viewer is always available after the configured pagers.
func withDefaults(cfg Config) Config {
	if len(cfg.Diff.Pagers) == 0 {
		if _, err := exec.LookPath("hunk"); err == nil {
			cfg.Diff.Pagers = []Pager{{Command: "hunk patch {file}", Interactive: true}}
		}
	}
	return cfg
}
