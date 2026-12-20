package main

import (
	"math"
	"time"
)

// The status page charts each account's quota use over the last day. The
// plugin keeps one sample per historyStep in memory, so the chart starts
// empty when the core restarts.
const (
	historySpan = 24 * time.Hour
	historyStep = 10 * time.Minute
)

// sample is an account's use at one quota read. A negative value means the
// window was unknown.
type sample struct {
	at          time.Time
	week, short float64
}

// recordHistory adds a quota read to each account's history. A read in the
// same step as the previous sample replaces it, so the newest sample is
// always the latest read. The caller holds st.
func recordHistory(snap *snapshot) {
	if st.history == nil {
		st.history = map[string][]sample{}
	}
	now := snap.fetchedAt
	for id, a := range snap.accounts {
		if !a.hasData() {
			continue
		}
		s := sample{at: now, week: usedAt(a.week, now), short: usedAt(a.short, now)}
		h := st.history[id]
		if n := len(h); n > 0 && h[n-1].at.Truncate(historyStep).Equal(now.Truncate(historyStep)) {
			h[n-1] = s
		} else {
			h = append(h, s)
		}
		cut := 0
		for cut < len(h) && now.Sub(h[cut].at) > historySpan {
			cut++
		}
		st.history[id] = h[cut:]
	}
	for id := range st.history {
		if _, ok := snap.accounts[id]; !ok {
			delete(st.history, id)
		}
	}
}

// usedAt is a window's use at a time: unknown is -1, and a window whose
// reset time has passed is empty.
func usedAt(w window, now time.Time) float64 {
	w, _ = effective(w, now)
	if !w.known {
		return -1
	}
	return math.Round(w.used*10) / 10
}

// historyOf returns an account's samples for the status page. The caller
// holds st.
func historyOf(id string) [][]any {
	h := st.history[id]
	if len(h) == 0 {
		return nil
	}
	out := make([][]any, len(h))
	for i, s := range h {
		out[i] = []any{s.at.Unix(), percentOrNil(s.week), percentOrNil(s.short)}
	}
	return out
}

func percentOrNil(v float64) any {
	if v < 0 {
		return nil
	}
	return v
}
