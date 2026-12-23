package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the plugin's block under plugins.configs.pullsweight.
type Config struct {
	DataFile string `yaml:"data_file"`
}

const defaultDataFile = "~/.config/pullsweight/usage.db"

type settings struct {
	dataFile string // ~ expanded
}

func parseConfig(raw []byte) (settings, error) {
	var c Config
	if len(raw) > 0 {
		if err := yaml.Unmarshal(raw, &c); err != nil {
			return settings{}, fmt.Errorf("pullsweight config: %w", err)
		}
	}
	path := strings.TrimSpace(c.DataFile)
	if path == "" {
		path = defaultDataFile
	}
	path, err := expandHome(path)
	if err != nil {
		return settings{}, fmt.Errorf("pullsweight config: data_file: %w", err)
	}
	return settings{dataFile: path}, nil
}

func expandHome(p string) (string, error) {
	if p != "~" && !strings.HasPrefix(p, "~/") && !strings.HasPrefix(p, `~\`) {
		return filepath.Clean(p), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, p[1:]), nil
}
