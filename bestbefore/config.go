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

// Config is the plugin's block under plugins.configs.bestbefore.
type Config struct {
	ManagementURL       string   `yaml:"management_url"`
	ManagementKey       string   `yaml:"management_key"`
	ManagementKeyFile   string   `yaml:"management_key_file"`
	RefreshSeconds      *int     `yaml:"refresh_seconds"`
	UsageRefreshSeconds *int     `yaml:"usage_refresh_seconds"`
	Gate5h              *float64 `yaml:"gate_5h"`
	Gate7d              *float64 `yaml:"gate_7d"`
	TieHours            *float64 `yaml:"tie_hours"`
	HistoryFile         string   `yaml:"history_file"`
	AutoUseResets       bool     `yaml:"auto_use_resets"`
}

const (
	defaultURL          = "http://127.0.0.1:8317"
	defaultRefresh      = 30
	defaultUsageRefresh = 600
	defaultGate5h       = 90
	defaultGate7d       = 98
	defaultTieHours     = 12
	defaultHistoryFile  = "~/.config/bestbefore/history.db"
)

// rules are the ranking settings.
type rules struct {
	gate5h float64 // percent of the 5-hour window at which an account is held back
	gate7d float64 // the same for the weekly window
	tie    time.Duration
}

// settings is the parsed config.
type settings struct {
	url          string // management API base, without a trailing slash
	key          string // inline management key
	keyFile      string // file holding the management key, ~ expanded
	refresh      time.Duration
	usageRefresh time.Duration
	rules        rules
	autoUse      bool   // use banked resets that are about to expire
	historyFile  string // absolute; empty when the default needs a home folder the core doesn't have
}

func parseConfig(raw []byte) (settings, error) {
	var c Config
	if len(raw) > 0 {
		if err := yaml.Unmarshal(raw, &c); err != nil {
			return settings{}, fmt.Errorf("bestbefore config: %w", err)
		}
	}
	s := settings{
		url:          strings.TrimRight(strings.TrimSpace(c.ManagementURL), "/"),
		key:          strings.TrimSpace(c.ManagementKey),
		keyFile:      strings.TrimSpace(c.ManagementKeyFile),
		refresh:      defaultRefresh * time.Second,
		usageRefresh: defaultUsageRefresh * time.Second,
		rules:        rules{gate5h: defaultGate5h, gate7d: defaultGate7d, tie: defaultTieHours * time.Hour},
	}
	if s.url == "" {
		s.url = defaultURL
	}
	u, err := url.Parse(s.url)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return settings{}, fmt.Errorf("bestbefore config: management_url %q must be an http or https address", s.url)
	}
	// The management key travels in every poll, so plain http is only allowed
	// on this machine.
	if u.Scheme == "http" && !isLoopback(u.Hostname()) {
		return settings{}, fmt.Errorf("bestbefore config: management_url %q sends the management key unencrypted. Use https, or the core's address on this machine", s.url)
	}
	if s.keyFile != "" {
		s.keyFile = expandHome(s.keyFile)
	}
	if c.RefreshSeconds != nil {
		if *c.RefreshSeconds < 5 || *c.RefreshSeconds > 3600 {
			return settings{}, fmt.Errorf("bestbefore config: refresh_seconds must be between 5 and 3600")
		}
		s.refresh = time.Duration(*c.RefreshSeconds) * time.Second
	}
	if c.UsageRefreshSeconds != nil {
		n := *c.UsageRefreshSeconds
		if n != 0 && (n < 60 || n > 86400) {
			return settings{}, fmt.Errorf("bestbefore config: usage_refresh_seconds must be 0 or between 60 and 86400")
		}
		s.usageRefresh = time.Duration(n) * time.Second
	}
	if s.autoUse = c.AutoUseResets; s.autoUse && s.usageRefresh == 0 {
		return settings{}, fmt.Errorf("bestbefore config: auto_use_resets needs provider checks, so usage_refresh_seconds can't be 0")
	}
	if c.Gate5h != nil {
		if *c.Gate5h <= 0 || *c.Gate5h > 100 {
			return settings{}, fmt.Errorf("bestbefore config: gate_5h is a percent, above 0 and at most 100")
		}
		s.rules.gate5h = *c.Gate5h
	}
	if c.Gate7d != nil {
		if *c.Gate7d <= 0 || *c.Gate7d > 100 {
			return settings{}, fmt.Errorf("bestbefore config: gate_7d is a percent, above 0 and at most 100")
		}
		s.rules.gate7d = *c.Gate7d
	}
	if c.TieHours != nil {
		if *c.TieHours < 0 || *c.TieHours > 168 {
			return settings{}, fmt.Errorf("bestbefore config: tie_hours must be between 0 and 168")
		}
		s.rules.tie = time.Duration(*c.TieHours * float64(time.Hour))
	}
	hf := strings.TrimSpace(c.HistoryFile)
	if hf == "" {
		// Without a home folder the default can't resolve, and history stays
		// in memory. The status page says so.
		if p := expandHome(defaultHistoryFile); filepath.IsAbs(p) {
			s.historyFile = p
		}
	} else if s.historyFile = expandHome(hf); !filepath.IsAbs(s.historyFile) {
		return settings{}, fmt.Errorf("bestbefore config: history_file %q must be an absolute path or start with ~/", hf)
	}
	return s, nil
}

// managementKey returns the key from management_key, else from
// management_key_file. The file is read on every poll, so a rotated key is
// picked up without a reload.
func (s settings) managementKey() (string, error) {
	if s.key != "" {
		return s.key, nil
	}
	if s.keyFile == "" {
		return "", fmt.Errorf("set management_key or management_key_file so the plugin can read quota from the management API")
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

func (s settings) keySource() string {
	switch {
	case s.key != "":
		return "management_key"
	case s.keyFile != "":
		return "management_key_file"
	}
	return ""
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
