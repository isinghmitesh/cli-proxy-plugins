package main

import (
	"math"
	"sort"
	"time"
)

type switchView struct {
	At      time.Time `json:"at"`
	To      string    `json:"to"`
	Account string    `json:"account"`
	Window  string    `json:"window"`
	Gate    float64   `json:"gate,omitempty"` // zero means the window resets
}

func (w *windowView) project(now time.Time, gate float64, minimum time.Duration) {
	if w == nil || !w.Running || w.MissingUse || w.StartsAt.IsZero() || w.Blocked {
		return
	}
	elapsed := now.Sub(w.StartsAt)
	if elapsed < minimum {
		return
	}
	span := w.ResetsAt.Sub(w.StartsAt)
	used := w.UsedPercent * float64(span) / float64(elapsed)
	unused := math.Round(max(0, 100-used))
	w.Unused = &unused
	if w.UsedPercent < gate && used > gate {
		w.GateAt = w.StartsAt.Add(time.Duration(float64(span) * gate / used))
	}
}

// Only a gate crossing or reset can change the order without a new reading.
// Replay those events with the same tie and held-back rules as the advisor.
func (pr *providerRanking) forecast(cands []candidate, accounts map[string]account, now time.Time, r rules) {
	for _, x := range pr.NotOffered {
		x.Week.project(now, r.gate7d, time.Hour)
		x.FiveHour.project(now, r.gate5h, 5*time.Minute)
	}
	var events []switchView
	for _, p := range pr.Places {
		add := func(w *windowView, name string, gate float64, min time.Duration) {
			w.project(now, gate, min)
			if w == nil || !w.Running {
				return
			}
			e := switchView{At: w.ResetsAt, Account: p.ID, Window: name}
			events = append(events, e)
			if !w.GateAt.IsZero() {
				e.At, e.Gate = w.GateAt, gate
				events = append(events, e)
			}
		}
		add(p.Week, "weekly", r.gate7d, time.Hour)
		add(p.FiveHour, "5-hour", r.gate5h, 5*time.Minute)
	}
	if pr.Next == "" || len(cands) < 2 {
		return
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	future := make(map[string]account, len(cands))
	for _, c := range cands {
		future[c.ID] = accounts[c.ID]
	}
	for i, e := range events {
		if e.Gate != 0 {
			a := future[e.Account]
			if e.Window == "weekly" {
				a.week.used = e.Gate
			} else {
				a.short.used = e.Gate
			}
			future[e.Account] = a
		}
		if i+1 < len(events) && events[i+1].At.Equal(e.At) {
			continue
		}
		if next, ok := choose(rank(cands, future, e.At, r)); ok && next.ID != pr.Next {
			e.To = next.ID
			pr.Switch = &e
			return
		}
	}
}
