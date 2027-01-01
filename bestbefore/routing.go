package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
)

// routingConfig is the part of the core's config that decides how much say
// the plugin has. The core asks the plugin only while session affinity is on.
// Otherwise, and whenever the plugin declines, the core picks from its
// highest-priority tier with the routing strategy.
type routingConfig struct {
	read            bool
	err             string // why the config couldn't be read
	sessionAffinity bool
	strategy        string
	keyPriorities   []int // API keys in the config, which the Routing page lists with the auth files
}

// keyGroup is a group of API keys under api-keys.<provider> in the core's
// config. A key without a priority has its group's, and a group without one has
// priority 0. An openai-compatibility group counts once, because its keys can't
// have their own.
type keyGroup struct {
	Priority int `json:"priority"`
	Keys     []struct {
		Priority *int `json:"priority"`
	} `json:"keys"`
}

func parseRouting(body []byte) (routingConfig, error) {
	var cfg struct {
		Routing struct {
			Strategy        string `json:"strategy"`
			SessionAffinity bool   `json:"session-affinity"`
		} `json:"routing"`
		APIKeys map[string]json.RawMessage `json:"api-keys"`
	}
	if err := json.Unmarshal(body, &cfg); err != nil {
		return routingConfig{}, fmt.Errorf("read config response: %w", err)
	}
	r := routingConfig{read: true, sessionAffinity: cfg.Routing.SessionAffinity, strategy: normalizeStrategy(cfg.Routing.Strategy)}
	for _, provider := range slices.Sorted(maps.Keys(cfg.APIKeys)) {
		var groups []keyGroup
		if json.Unmarshal(cfg.APIKeys[provider], &groups) != nil {
			continue
		}
		for _, g := range groups {
			if provider == "openai-compatibility" {
				r.keyPriorities = append(r.keyPriorities, g.Priority)
				continue
			}
			for _, k := range g.Keys {
				p := g.Priority
				if k.Priority != nil {
					p = *k.Priority
				}
				r.keyPriorities = append(r.keyPriorities, p)
			}
		}
	}
	return r, nil
}

// normalizeStrategy matches the core's strategy aliases.
func normalizeStrategy(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "weighted-round-robin", "weightedroundrobin", "wrr":
		return "weighted-round-robin"
	case "fill-first", "fillfirst", "ff":
		return "fill-first"
	default:
		return "round-robin"
	}
}

// corePick is the account the core would have picked from cands on its own,
// or empty when the plugin can't know. With fill-first, CLIProxyAPI 8.1.31
// takes the first account it offers from the highest priority. The other
// strategies go by the core's earlier picks, which it doesn't share. For
// Codex requests over a WebSocket, fill-first can skip accounts, and the core
// doesn't say which requests those are.
func corePick(cands []candidate, strategy string) string {
	if strategy != "fill-first" {
		return ""
	}
	var first candidate
	for i, c := range cands {
		if c.Provider == "codex" {
			return ""
		}
		if i == 0 || c.Priority > first.Priority {
			first = c
		}
	}
	return first.ID
}

// tierList returns the distinct credential priorities, highest first. The
// Routing page numbers its tiers in this order, from tier 1, and counts
// disabled credentials too.
func tierList(snap *snapshot) []int {
	seen := map[int]bool{}
	for _, a := range snap.accounts {
		seen[a.priority] = true
	}
	for _, p := range snap.routing.keyPriorities {
		seen[p] = true
	}
	tiers := make([]int, 0, len(seen))
	for p := range seen {
		tiers = append(tiers, p)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(tiers)))
	return tiers
}

// tierOf returns a priority's tier number, or 0 if no credential has it.
func tierOf(tiers []int, priority int) int {
	for i, p := range tiers {
		if p == priority {
			return i + 1
		}
	}
	return 0
}

// markTiers sets each place's tier, and marks a place that new sessions get
// before an account in a better tier, which the tiers alone would try first.
func markTiers(places []place, tiers []int) {
	for i := range places {
		places[i].Tier = tierOf(tiers, places[i].Priority)
	}
	best := 0 // the best tier among the places after i
	for i := len(places) - 1; i >= 0; i-- {
		if best > 0 && places[i].Tier > best {
			places[i].AheadOf = best
		}
		if t := places[i].Tier; t > 0 && (best == 0 || t < best) {
			best = t
		}
	}
}
