package main

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the plugin's block under plugins.configs.headstart.
type Config struct {
	ManagementURL     string   `yaml:"management_url"`
	ManagementKey     string   `yaml:"management_key"`
	ManagementKeyFile string   `yaml:"management_key_file"`
	WaitMinutes       *float64 `yaml:"wait_minutes"`
	ClaudeModel       string   `yaml:"claude_model"`
	CodexModel        string   `yaml:"codex_model"`
	HistoryFile       string   `yaml:"history_file"`
}

const (
	defaultURL         = "http://127.0.0.1:8317"
	defaultWait        = 3
	defaultClaudeModel = "claude-haiku-4-5-20251001"
	defaultCodexModel  = "gpt-5.6-luna"
	defaultHistoryFile = "~/.config/headstart/history.db"
)

// settings is the parsed config. Two equal ones need no restart of the loop.
type settings struct {
	url         string // management API base, without a trailing slash
	key         string // inline management key
	keyFile     string // file holding the management key, ~ expanded
	wait        time.Duration
	claudeModel string
	codexModel  string
	historyFile string // absolute; empty when the default needs a home folder the core doesn't have
}

func parseConfig(raw []byte) (settings, error) {
	var c Config
	if len(raw) > 0 {
		if err := yaml.Unmarshal(raw, &c); err != nil {
			return settings{}, fmt.Errorf("headstart config: %w", err)
		}
	}
	s := settings{
		url:         strings.TrimRight(firstNonEmpty(c.ManagementURL, defaultURL), "/"),
		key:         strings.TrimSpace(c.ManagementKey),
		keyFile:     expandHome(strings.TrimSpace(c.ManagementKeyFile)),
		wait:        defaultWait * time.Minute,
		claudeModel: firstNonEmpty(c.ClaudeModel, defaultClaudeModel),
		codexModel:  firstNonEmpty(c.CodexModel, defaultCodexModel),
	}
	u, err := url.Parse(s.url)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return settings{}, fmt.Errorf("headstart config: management_url %q must be an http or https address", s.url)
	}
	// The management key travels in every request, so plain http is only
	// allowed on this machine.
	if u.Scheme == "http" && !isLoopback(u.Hostname()) {
		return settings{}, fmt.Errorf("headstart config: management_url %q sends the management key unencrypted. Use https, or the core's address on this machine", s.url)
	}
	if c.WaitMinutes != nil {
		if !(*c.WaitMinutes > 0 && *c.WaitMinutes <= 60) {
			return settings{}, fmt.Errorf("headstart config: wait_minutes must be above 0 and at most 60")
		}
		s.wait = time.Duration(*c.WaitMinutes * float64(time.Minute))
	}
	hf := strings.TrimSpace(c.HistoryFile)
	if hf == "" {
		// Without a home folder the default can't resolve, and history stays
		// in memory. The status page says so.
		if p := expandHome(defaultHistoryFile); filepath.IsAbs(p) {
			s.historyFile = p
		}
	} else if s.historyFile = expandHome(hf); !filepath.IsAbs(s.historyFile) {
		return settings{}, fmt.Errorf("headstart config: history_file %q must be an absolute path or start with ~/", hf)
	}
	return s, nil
}

// managementKey returns the key from management_key, else from
// management_key_file. The file is read every time, so a rotated key is
// picked up without a reload.
func (s settings) managementKey() (string, error) {
	if s.key != "" {
		return s.key, nil
	}
	if s.keyFile == "" {
		return "", fmt.Errorf("set management_key_file or management_key so the plugin can use the management API")
	}
	raw, err := os.ReadFile(s.keyFile)
	if err != nil {
		return "", fmt.Errorf("read management_key_file: %w", err)
	}
	k := strings.TrimSpace(string(raw))
	if k == "" {
		return "", fmt.Errorf("management_key_file %s is empty", s.keyFile)
	}
	return k, nil
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}
