package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	shortLength = 5 * time.Hour
	weekLength  = 7 * 24 * time.Hour
)

// window is one reading of a quota window. A zero resetAt means that the
// limit exists and no window is running.
type window struct {
	known      bool
	used       float64 // percent, 0 to 100
	resetAt    time.Time
	observedAt time.Time
}

func (w window) running(now time.Time) bool { return w.known && w.resetAt.After(now) }

// usedUp reports whether the window has nothing left until it resets.
func (w window) usedUp(now time.Time) bool { return w.running(now) && w.used >= 100 }

// reading is what one answer said about an account's quota.
type reading struct {
	short, week window
	refused     bool // the provider takes no requests now
}

// account is one credential in the core's list.
type account struct {
	id        string
	label     string
	provider  string
	authIndex string
	accountID string // Codex only
	priority  int
	disabled  bool
	usedAt    time.Time // the last answer the core got with it. The plugin's own calls don't count
	quota     reading   // from that answer
}

func parseAuthFiles(body []byte) ([]account, error) {
	var resp struct {
		Files []struct {
			ID          string          `json:"id"`
			AuthIndex   string          `json:"auth_index"`
			AccountType string          `json:"account_type"`
			AccountID   string          `json:"chatgpt_account_id"`
			IDToken     json.RawMessage `json:"id_token"`
			Provider    string          `json:"provider"`
			Type        string          `json:"type"`
			Name        string          `json:"name"`
			Label       string          `json:"label"`
			Email       string          `json:"email"`
			Priority    int             `json:"priority"`
			Disabled    bool            `json:"disabled"`
			Quota       struct {
				ObservedAt time.Time         `json:"observed_at"`
				Signals    map[string]string `json:"signals"`
			} `json:"quota"`
		} `json:"files"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("read credentials response: %w", err)
	}
	var out []account
	for _, f := range resp.Files {
		a := account{
			id:        strings.TrimSpace(f.ID),
			label:     firstNonEmpty(f.Label, f.Email, f.Name, f.ID),
			provider:  strings.ToLower(firstNonEmpty(f.Provider, f.Type)),
			authIndex: strings.TrimSpace(f.AuthIndex),
			priority:  f.Priority,
			disabled:  f.Disabled,
			usedAt:    f.Quota.ObservedAt,
		}
		// Only subscriptions have 5-hour windows.
		if a.id == "" || a.authIndex == "" || strings.EqualFold(f.AccountType, "api_key") || (a.provider != "claude" && a.provider != "codex") {
			continue
		}
		if a.provider == "codex" {
			var claims struct {
				AccountID string `json:"chatgpt_account_id"`
			}
			_ = json.Unmarshal(f.IDToken, &claims)
			a.accountID = firstNonEmpty(f.AccountID, claims.AccountID)
		}
		a.quota = readHeaders(a.provider, f.Quota.Signals, f.Quota.ObservedAt)
		out = append(out, a)
	}
	return out, nil
}

// readHeaders reads the rate-limit headers of an answer from the provider.
//
// Claude sends anthropic-ratelimit-unified-5h-utilization as a fraction,
// -5h-reset in Unix seconds and -5h-status, and the same with 7d for the week.
//
// Codex sends x-codex-primary-used-percent, -reset-at in Unix seconds and
// -window-minutes, and the same with secondary. The length says which window
// it is: 300 minutes for 5 hours, 10080 for a week.
func readHeaders(provider string, headers map[string]string, at time.Time) reading {
	h := make(map[string]string, len(headers))
	for k, v := range headers {
		h[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	var r reading
	if provider == "claude" {
		read := func(p string) window {
			w := window{observedAt: at}
			used, ok := number(h[p+"utilization"])
			w.used = used * 100
			w.resetAt, w.known = unixTime(h[p+"reset"])
			if strings.EqualFold(h[p+"status"], "rejected") {
				w.used, ok = 100, true
			}
			w.known = w.known && ok
			return w
		}
		r.short = read("anthropic-ratelimit-unified-5h-")
		r.week = read("anthropic-ratelimit-unified-7d-")
		return r
	}
	for i, name := range []string{"primary", "secondary"} {
		p := "x-codex-" + name + "-"
		used, ok := number(h[p+"used-percent"])
		if !ok {
			continue
		}
		w := window{known: true, used: used, observedAt: at}
		if t, ok := unixTime(h[p+"reset-at"]); ok {
			w.resetAt = t
		} else if sec, ok := number(h[p+"reset-after-seconds"]); ok {
			w.resetAt = at.Add(seconds(sec))
		} else {
			continue
		}
		minutes, ok := number(h[p+"window-minutes"])
		r.setCodex(w, i, minutes, ok)
	}
	return r
}

// setCodex keeps the 5-hour and weekly windows. Without a length the primary
// window is the 5-hour one and the secondary the weekly one. A length of 0 is
// a limit the plan doesn't have, and other lengths, such as the 30 days of
// some plans, don't matter here.
func (r *reading) setCodex(w window, i int, minutes float64, hasLength bool) {
	switch {
	case minutes > 0 && minutes <= 24*60, !hasLength && i == 0:
		r.short = w
	case minutes >= 6*24*60 && minutes <= 8*24*60, !hasLength && i == 1:
		r.week = w
	}
}

var errUnreadable = errors.New("The provider's quota answer wasn't readable")

// parseUsage reads the answer of a provider's usage endpoint. An account whose
// plan has no 5-hour limit gets a reading without a known short window.
func parseUsage(provider string, body []byte, now time.Time) (reading, error) {
	var r reading
	var root map[string]json.RawMessage
	if json.Unmarshal(body, &root) != nil {
		return r, errUnreadable
	}
	if provider == "claude" {
		read := func(name string) (window, bool) {
			raw, ok := root[name]
			var l struct {
				Used  float64   `json:"utilization"`
				Reset time.Time `json:"resets_at"`
			}
			// null means that no window is running.
			if !ok || json.Unmarshal(raw, &l) != nil {
				return window{}, false
			}
			return window{known: true, used: l.Used, resetAt: l.Reset, observedAt: now}, true
		}
		var ok bool
		if r.short, ok = read("five_hour"); !ok {
			return r, errUnreadable
		}
		r.week, _ = read("seven_day")
		return r, nil
	}
	type codexWindow struct {
		Used    float64  `json:"used_percent"`
		ResetAt float64  `json:"reset_at"`
		After   float64  `json:"reset_after_seconds"`
		Length  *float64 `json:"limit_window_seconds"`
	}
	var limits struct {
		Allowed *bool        `json:"allowed"`
		Reached bool         `json:"limit_reached"`
		First   *codexWindow `json:"primary_window"`
		Second  *codexWindow `json:"secondary_window"`
	}
	raw, ok := root["rate_limit"]
	if !ok || json.Unmarshal(raw, &limits) != nil || (limits.First == nil && limits.Second == nil) {
		return r, errUnreadable
	}
	r.refused = limits.Reached || (limits.Allowed != nil && !*limits.Allowed)
	for i, c := range []*codexWindow{limits.First, limits.Second} {
		if c == nil {
			continue
		}
		w := window{known: true, used: c.Used, observedAt: now}
		if c.ResetAt > 0 {
			w.resetAt = time.Unix(int64(c.ResetAt), 0)
		} else if c.After > 0 {
			w.resetAt = now.Add(seconds(c.After))
		}
		var minutes float64
		if c.Length != nil {
			minutes = *c.Length / 60
			// Without a running window Codex answers as if one started now.
			if c.Used == 0 && w.resetAt.Sub(now) >= seconds(*c.Length)-time.Minute {
				w.resetAt = time.Time{}
			}
		}
		r.setCodex(w, i, minutes, c.Length != nil)
	}
	return r, nil
}

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func number(s string) (float64, bool) {
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil && f >= 0 && !math.IsInf(f, 0)
}

func unixTime(s string) (time.Time, bool) {
	sec, ok := number(s)
	if !ok || sec < 1e9 || sec > 253402300799 {
		return time.Time{}, false
	}
	return time.Unix(int64(sec), 0), true
}
