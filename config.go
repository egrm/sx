package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	URL string `json:"url"`
}

func configDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "sx")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "sx")
}

func configPath() string {
	return filepath.Join(configDir(), "config.json")
}

func loadConfig() (Config, error) {
	if u := os.Getenv("SX_URL"); u != "" {
		return Config{URL: u}, nil
	}
	data, err := os.ReadFile(configPath())
	if err != nil {
		return Config{}, fmt.Errorf("no SearXNG instance configured (set SX_URL or run 'sx config set url <url>')")
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, fmt.Errorf("invalid config: %w", err)
	}
	if c.URL == "" {
		return Config{}, fmt.Errorf("no SearXNG instance configured (set SX_URL or run 'sx config set url <url>')")
	}
	return c, nil
}

func saveConfig(c Config) error {
	dir := configDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, _ := json.Marshal(c)
	return os.WriteFile(configPath(), data, 0644)
}
