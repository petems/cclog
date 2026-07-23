// Package config loads claudger's on-disk configuration from
// $XDG_CONFIG_HOME/claudger/config.toml (or the platform equivalent from
// os.UserConfigDir). Every field is optional; a missing file yields the
// zero-value Config without an error.
package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config is the top-level structure loaded from config.toml.
type Config struct {
	// Opener is the command run to open a converted Markdown file. When
	// empty, claudger falls back to $EDITOR → $VISUAL → nano/vim/vi/emacs.
	Opener string `toml:"opener"`
	// OpenerArgs are argv entries inserted between Opener and the filename
	// (e.g. ["--wait"] for VS Code's blocking mode).
	OpenerArgs []string `toml:"opener_args"`
	// Summarise groups defaults for the `claudger summarise` subcommand.
	Summarise SummariseConfig `toml:"summarise"`
	// Anthropic groups API-summariser settings.
	Anthropic AnthropicConfig `toml:"anthropic"`
}

// SummariseConfig collects defaults for the summarise verb.
type SummariseConfig struct {
	// DefaultSince is the default --since spec ("today", "1d", RFC3339…).
	DefaultSince string `toml:"default_since"`
	// DefaultProject is the default --project spec (cwd | global | absolute).
	DefaultProject string `toml:"default_project"`
}

// AnthropicConfig collects settings for the hand-rolled Messages API client.
type AnthropicConfig struct {
	// APIKey overrides $ANTHROPIC_API_KEY when set.
	APIKey string `toml:"api_key"`
	// Model overrides the built-in default when set.
	Model string `toml:"model"`
}

// ConfigPath returns the resolved config file path (whether or not it
// exists), suitable for logging and for tests that want to seed a fixture.
func ConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(dir, "claudger", "config.toml"), nil
}

// Load reads the on-disk config. Absence of the file is not an error; only
// malformed TOML or unreadable disk state produce an error.
func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	return loadFrom(path)
}

// LoadFrom loads the config from an explicit path — exposed for tests and
// for future --config <path> support.
func LoadFrom(path string) (*Config, error) {
	return loadFrom(path)
}

func loadFrom(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	cfg := &Config{}
	if _, err := toml.NewDecoder(f).Decode(cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

// OpenerCommand builds the *exec.Cmd used to open a converted Markdown file.
// Precedence:
//  1. cfg.Opener (with cfg.OpenerArgs prepended before the filename).
//  2. $EDITOR
//  3. $VISUAL
//  4. First existing entry from ["nano", "vim", "vi", "emacs"]
//
// Returns nil when no opener can be resolved.
func (cfg *Config) OpenerCommand(filepath string) *exec.Cmd {
	if cfg != nil && cfg.Opener != "" {
		argv := append([]string(nil), cfg.OpenerArgs...)
		argv = append(argv, filepath)
		return exec.Command(cfg.Opener, argv...)
	}
	return fallbackEditorCommand(filepath)
}

// fallbackEditorCommand preserves the historical upstream cclog behavior
// (EDITOR → VISUAL → nano/vim/vi/emacs) so users without a config file get
// the same experience they had before.
func fallbackEditorCommand(path string) *exec.Cmd {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = os.Getenv("VISUAL")
	}
	if editor == "" {
		for _, e := range []string{"nano", "vim", "vi", "emacs"} {
			if _, err := exec.LookPath(e); err == nil {
				editor = e
				break
			}
		}
	}
	if editor == "" {
		return nil
	}
	return exec.Command(editor, path)
}
