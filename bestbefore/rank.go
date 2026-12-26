package main

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"
)

// candidate is an account the core offers for a new session binding.
type candidate struct {
	ID       string
	Provider string
	Priority int
}

// Groups, in the order new sessions try them.
const (
	groupReady    = "ready"     // has quota data and is under both gates
	groupNoData   = "no data"   // neither source has a reading
	groupHeldBack = "held back" // at or over a gate, or refused by the provider
)

// place is one account's position in the ranking, with the reason.
type place struct {
	ID         string      `json:"id"`
	Provider   string      `json:"provider"`
	Label      string      `json:"label"`
	Priority   int         `json:"priority"`
	Tier       int         `json:"tier,omitempty"`          // the Routing page tier that holds this priority, from 1
	AheadOf    int         `json:"ahead_of_tier,omitempty"` // the best tier this account goes ahead of in the order
	Group      string      `json:"group"`
	TieGroup   int         `json:"tie_group,omitempty"` // ready accounts whose weekly resets count as a tie share a number
	Reason     string      `json:"reason"`
	LastUsed   time.Time   `json:"last_used_at,omitzero"` // when the core last got a response with this account
	APIKey     bool        `json:"api_key,omitempty"`     // the plugin doesn't check the provider for API keys
	UsageError string      `json:"usage_error,omitempty"`
	RetryAt    time.Time   `json:"retry_at,omitzero"`
	Week       *windowView `json:"week,omitempty"`
	FiveHour   *windowView `json:"five_hour,omitempty"`
	Resets     []resetView `json:"resets,omitempty"`      // unused banked resets, soonest expiry first
	ResetError string      `json:"reset_error,omitempty"` // the last check for resets failed
	UseUpBy    time.Time   `json:"use_up_by,omitzero"`    // the deadline a banked reset gives this account in the order
	History    [][]any     `json:"history,omitempty"`     // [unix seconds, weekly %, 5-hour %] samples, oldest first; null when unknown

	resetExpiry time.Time // when the banked reset behind UseUpBy expires
}

type windowView struct {
	Source      string    `json:"source,omitempty"`
	ObservedAt  time.Time `json:"observed_at,omitzero"`
	MissingUse  bool      `json:"missing_use,omitempty"`
	Unused      *float64  `json:"projected_unused_percent,omitempty"`
	UnusedLow   *float64  `json:"projected_unused_low_percent,omitempty"` // the range around Unused, see misses
	UnusedHigh  *float64  `json:"projected_unused_high_percent,omitempty"`
	Pace        *float64  `json:"pace_per_hour,omitempty"` // percent of the window used per hour, which the estimates assume
	GateAt      time.Time `json:"gate_at,omitzero"`
	UsedPercent float64   `json:"used_percent"`
	Running     bool      `json:"running"`
	ResetsAt    time.Time `json:"resets_at,omitzero"`
	StartsAt    time.Time `json:"starts_at,omitzero"`   // when the running window began, if its length is known
	RefilledAt  time.Time `json:"refilled_at,omitzero"` // when a reset last refilled the running window
	Blocked     bool      `json:"blocked,omitempty"`    // the provider refused requests in this window
}

type ranked struct {
	place
	acct    account
	short   window
	week    window
	running struct{ short, week bool }
	plan    resetPlan
	unblock time.Time
}

// effective is a window as of now. A window whose reset time has passed is
// over: nothing is used and no window is running until the next request.
func effective(w window, now time.Time) (window, bool) {
	if !w.known {
		return w, false
	}
	if !w.resetAt.IsZero() && !now.Before(w.resetAt) {
		return window{known: true, source: w.source, observedAt: w.observedAt}, false
	}
	return w, !w.resetAt.IsZero()
}

// rank orders the candidates for a new session binding:
//
//  1. Ready accounts first. They are sorted by deadline, soonest first: the
//     weekly reset, because quota left on that account is lost first, or the
//     time to have the week used up so a banked reset adds the most
//     (planResets), if that is sooner. Deadlines within r.tie of the first
//     account in a group count as a tie, and the tie goes to the soonest
//     5-hour reset. An account with no deadline goes after the ones that
//     have one, so a fresh window isn't opened early.
//  2. Accounts without quota data next, highest core priority first.
//  3. Held-back accounts last, the one that frees up first at the front.
func rank(cands []candidate, accts map[string]account, now time.Time, r rules) []place {
	var ready, noData, held []*ranked
	for _, c := range cands {
		a, ok := accts[c.ID]
		e := &ranked{acct: a}
		e.ID, e.Provider, e.Priority = c.ID, c.Provider, c.Priority
		e.Label = c.ID
		if ok {
			e.Label, e.APIKey, e.LastUsed = a.label, a.apiKey, a.usedAt
			if a.usage.err != "" {
				e.UsageError, e.RetryAt = a.usage.err, a.usage.next
			}
			e.ResetError = a.resets.err
			if e.Provider == "" {
				e.Provider = a.provider
			}
		}
		if !ok || !a.hasData() {
			e.Group = groupNoData
			e.Reason = "No quota reading"
			noData = append(noData, e)
			continue
		}
		e.short, e.running.short = effective(a.short, now)
		e.week, e.running.week = effective(a.week, now)
		e.FiveHour = view(e.short, e.running.short)
		e.Week = view(e.week, e.running.week)
		e.plan = planResets(e.Provider, e.week, e.running.week, a.resets.list, now)
		e.Resets = viewResets(a, e.plan, now, r.gate7d, othersOut(accts, c.ID, now, r.gate7d))
		if !e.plan.by.IsZero() {
			e.UseUpBy, e.resetExpiry = e.plan.by, e.plan.now[0].expiresAt
		}
		if why, until := holdBack(e, r, now); why != "" {
			e.Group, e.Reason, e.unblock = groupHeldBack, why, until
			held = append(held, e)
			continue
		}
		e.Group = groupReady
		ready = append(ready, e)
	}

	orderReady(ready, r.tie)

	sort.SliceStable(noData, func(i, j int) bool {
		if noData[i].Priority != noData[j].Priority {
			return noData[i].Priority > noData[j].Priority
		}
		return noData[i].ID < noData[j].ID
	})
	sort.SliceStable(held, func(i, j int) bool {
		ki, kj := deadline(held[i].unblock), deadline(held[j].unblock)
		if ki != kj {
			return ki < kj
		}
		return held[i].ID < held[j].ID
	})

	out := make([]place, 0, len(cands))
	for _, group := range [][]*ranked{ready, noData, held} {
		for _, e := range group {
			out = append(out, e.place)
		}
	}
	return out
}

// usedUp reports whether an account's week has no quota left for new sessions.
func (a account) usedUp(now time.Time, gate float64) bool {
	week, running := effective(a.week, now)
	return running && !week.missingUse && (week.blocked || week.used >= gate) && !a.justRefilled(now)
}

// justRefilled reports whether the running week began or was refilled so
// recently that a high use can only be the old one, still reported.
func (a account) justRefilled(now time.Time) bool {
	return now.Sub(a.resets.usedAt) < resetPause || now.Sub(a.week.resetAt.Add(-weekLength)) < resetPause
}

// othersOut reports whether every other account of the same provider has its
// week used up and no banked reset that expires sooner, which would go first.
// One the provider hasn't fully answered for may still have quota or such a
// reset. One that the plugin doesn't check, or that has no quota to read,
// doesn't count.
func othersOut(accts map[string]account, id string, now time.Time, gate float64) bool {
	by := func(a account) int64 {
		if i := a.first("week", now); i >= 0 {
			return deadline(a.resets.list[i].expiresAt)
		}
		return math.MaxInt64
	}
	mine := by(accts[id])
	for other, a := range accts {
		if other == id || a.provider != accts[id].provider || !a.mayCheck() || !a.week.known && a.usage.err == errNoQuota.Error() {
			continue
		}
		if theirs := by(a); a.resets.readAt.IsZero() || a.resets.err != "" || !a.usedUp(now, gate) || theirs < mine || theirs == mine && theirs != math.MaxInt64 && other < id {
			return false
		}
	}
	return true
}

// holdBack returns why an account takes no new sessions, and when that ends.
func holdBack(e *ranked, r rules, now time.Time) (string, time.Time) {
	var why []string
	var until time.Time
	later := func(t time.Time) {
		if t.After(until) {
			until = t
		}
	}
	gated := func(w window, running bool, gate float64, name string) {
		// A window with usage but no reset time still counts.
		if !w.known || (!running && !w.resetAt.IsZero()) {
			return
		}
		switch {
		case w.blocked:
			why = append(why, name+" window refused requests")
		case w.used >= gate:
			why = append(why, fmt.Sprintf("%s window %s used, limit %s", name, pct(w.used), pct(gate)))
		default:
			return
		}
		later(w.resetAt)
	}
	gated(e.short, e.running.short, r.gate5h, "5-hour")
	gated(e.week, e.running.week, r.gate7d, "weekly")
	// A refusal that names no window lasts until the first window resets
	// after it was seen. Once any window has reset, the next response says
	// whether the account works again. Provider readings move the windows on,
	// so a refusal seen in headers uses the first reset those headers named.
	if len(why) == 0 && e.acct.blocked {
		soonest := e.acct.blockedUntil
		if soonest.IsZero() {
			for _, w := range []window{e.acct.short, e.acct.week} {
				if w.known && !w.resetAt.IsZero() && (soonest.IsZero() || w.resetAt.Before(soonest)) {
					soonest = w.resetAt
				}
			}
		}
		if now.Before(soonest) {
			why = append(why, "the provider refused requests")
			until = soonest
		}
	}
	if len(why) == 0 {
		return "", time.Time{}
	}
	s := strings.Join(why, "; ")
	return strings.ToUpper(s[:1]) + s[1:], until
}

// orderReady sorts ready accounts by deadline with tie groups, and gives each
// a reason.
func orderReady(ready []*ranked, tie time.Duration) {
	weekKey := func(e *ranked) int64 {
		if !e.plan.by.IsZero() {
			return deadline(e.plan.by)
		}
		if e.running.week {
			return deadline(e.week.resetAt)
		}
		return math.MaxInt64
	}
	shortKey := func(e *ranked) int64 {
		if e.running.short {
			return deadline(e.short.resetAt)
		}
		return math.MaxInt64
	}
	sort.SliceStable(ready, func(i, j int) bool {
		ki, kj := weekKey(ready[i]), weekKey(ready[j])
		if ki != kj {
			return ki < kj
		}
		return ready[i].ID < ready[j].ID
	})
	// Cut the sorted list into tie groups. A group starts at the account with
	// the soonest deadline and takes every account within tie of it.
	var groups [][]*ranked
	for i := 0; i < len(ready); {
		anchor := weekKey(ready[i])
		j := i + 1
		for j < len(ready) {
			k := weekKey(ready[j])
			sameGroup := k == anchor || (anchor != math.MaxInt64 && k != math.MaxInt64 && k-anchor <= int64(tie))
			if !sameGroup {
				break
			}
			j++
		}
		groups = append(groups, ready[i:j])
		i = j
	}
	n := 0
	for gi, g := range groups {
		sort.SliceStable(g, func(i, j int) bool {
			ki, kj := shortKey(g[i]), shortKey(g[j])
			if ki != kj {
				return ki < kj
			}
			wi, wj := weekKey(g[i]), weekKey(g[j])
			if wi != wj {
				return wi < wj
			}
			return g[i].ID < g[j].ID
		})
		byReset := slices.ContainsFunc(g, func(e *ranked) bool { return !e.plan.by.IsZero() })
		for _, e := range g {
			ready[n] = e
			n++
			switch {
			case !e.running.week && e.plan.by.IsZero():
				e.Reason = "No weekly window running"
			case len(g) > 1 && byReset:
				e.TieGroup = gi + 1
				e.Reason = fmt.Sprintf("Deadline within %s of another account, so the 5-hour reset decides", hours(tie))
			case !e.plan.by.IsZero():
				e.Reason = "Using up this week first makes its banked reset add the most"
			case len(g) > 1:
				e.TieGroup = gi + 1
				e.Reason = fmt.Sprintf("Weekly reset within %s of another account, so the 5-hour reset decides", hours(tie))
			default:
				e.Reason = "Ordered by weekly reset"
			}
		}
	}
}

// choose returns the account for a new session binding, or ok false when the
// plugin should leave the choice to the core: no candidate has quota data.
func choose(places []place) (place, bool) {
	for _, p := range places {
		if p.Group != groupNoData {
			return places[0], true
		}
	}
	return place{}, false
}

func view(w window, running bool) *windowView {
	if !w.known {
		return nil
	}
	v := &windowView{Source: w.source, ObservedAt: w.observedAt, MissingUse: w.missingUse, UsedPercent: math.Round(w.used*10) / 10, Running: running, Blocked: w.blocked}
	if running {
		v.ResetsAt = w.resetAt
		if w.length > 0 {
			v.StartsAt = w.resetAt.Add(-w.length)
		}
	}
	return v
}

// deadline orders times, with no time last.
func deadline(t time.Time) int64 {
	if t.IsZero() {
		return math.MaxInt64
	}
	return t.UnixNano()
}

func pct(v float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.1f", v), "0"), ".") + "%"
}

func hours(d time.Duration) string {
	n := strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.1f", d.Hours()), "0"), ".")
	if n == "1" {
		return "1 hour"
	}
	return n + " hours"
}
