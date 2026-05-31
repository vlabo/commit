package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	ModelURL     string `json:"model_url"`
	APIKey       string `json:"api_key"`
	Model        string `json:"model"`
	MaxDiffLines int    `json:"max_diff_lines"`
	HistoryCount int    `json:"history_count"`
	Conventional bool   `json:"conventional_commits"`
	Editor       string `json:"editor"`
}

func Default() Config {
	return Config{
		ModelURL:     "http://localhost:11434/v1",
		APIKey:       "dummy",
		Model:        "llama3",
		MaxDiffLines: 300,
		HistoryCount: 10,
		Conventional: true,
		Editor:       "hx",
	}
}

// Load merges: defaults < config file < env vars
func Load() (Config, error) {
	cfg := Default()

	path, err := findConfigFile()
	if err == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return cfg, fmt.Errorf("reading config: %w", err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("parsing config %s: %w", path, err)
		}
	}

	// Env overrides
	if v := os.Getenv("COMMITGEN_MODEL_URL"); v != "" {
		cfg.ModelURL = v
	}
	if v := os.Getenv("COMMITGEN_API_KEY"); v != "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("COMMITGEN_MODEL"); v != "" {
		cfg.Model = v
	}
	if v := os.Getenv("COMMITGEN_EDITOR"); v != "" {
		cfg.Editor = v
	}
	// Also respect the standard EDITOR env var as fallback
	if cfg.Editor == "hx" {
		if v := os.Getenv("EDITOR"); v != "" {
			cfg.Editor = v
		}
		if v := os.Getenv("VISUAL"); v != "" {
			cfg.Editor = v
		}
	}

	return cfg, nil
}

func findConfigFile() (string, error) {
	// 1. Current directory
	local := "commit-gen.json"
	if _, err := os.Stat(local); err == nil {
		return local, nil
	}

	// 2. Home directory
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	global := filepath.Join(home, ".config", "commit-gen", "config.json")
	if _, err := os.Stat(global); err == nil {
		return global, nil
	}

	return "", fmt.Errorf("no config file found")
}

// WriteDefault writes a starter config to ~/.config/commit-gen/config.json
func WriteDefault() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".config", "commit-gen")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	path := filepath.Join(dir, "config.json")
	data, err := json.MarshalIndent(Default(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
