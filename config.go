package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// BackupConfig defines a single backup source.
type BackupConfig struct {
	Name      string `json:"name"`      // display name
	Source    string `json:"source"`    // rsync-style source: "host:path" or "/local/path"
	Dest      string `json:"dest"`      // local directory to store zips
	Method    string `json:"method"`    // "rsync" (default) or "copy" (local)
	Password  string `json:"password"`  // per-backup password (overrides master for this backup)
	Retention int    `json:"retention"` // max unique versions to keep (default 7)
	Schedule  string `json:"schedule"`  // "@hourly" (default, only supported value for now)
	Enabled   bool   `json:"enabled"`   // true by default
}

// Config is the top-level configuration file.
type Config struct {
	Backups []BackupConfig `json:"backups"`
}

// defaultConfigDir is ~/.config/gob-cli.
func defaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home dir: %v", err)
	}
	return filepath.Join(home, ".config", "gob-cli"), nil
}

// configPath returns the path to config.json.
func configPath() (string, error) {
	dir, err := defaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// LoadConfig reads config.json from ~/.config/gob-cli/config.json.
// Returns a default config if the file doesn't exist.
func LoadConfig() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// No config yet — return a valid empty config
			return &Config{Backups: []BackupConfig{}}, nil
		}
		return nil, fmt.Errorf("read %s: %v", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %v", path, err)
	}

	// Apply defaults
	for i := range cfg.Backups {
		b := &cfg.Backups[i]
		if b.Method == "" {
			b.Method = "rsync"
		}
		if b.Retention <= 0 {
			b.Retention = 7
		}
		if b.Schedule == "" {
			b.Schedule = "@hourly"
		}
	}

	return &cfg, nil
}

// SaveConfig writes config.json to disk. Creates the config directory if needed.
func SaveConfig(cfg *Config) error {
	dir, err := defaultConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("mkdir %s: %v", dir, err)
	}

	path := filepath.Join(dir, "config.json")
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write %s: %v", path, err)
	}
	return nil
}
