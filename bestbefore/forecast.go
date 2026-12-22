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
	Window  string    `json:"window"`         // "weekly", "5-hour", or "banked reset" when one expires
	Gate    float64   `json:"gate,omitempty"` // zero means the window resets
}

// Weekly pace is measured over the last paceSpan. In a week's last day it's
// measured over as much time as is left, so a late push shows in the forecast,
// but never over less than paceMinimum: providers report whole percents, and
// one step over ten minutes would read as 6% an hour.
const (
	paceSpan    = 24 * time.Hour
	paceMinimum = time.Hour
)

// began is when the window's use started from zero. A used banked reset empties
// the window without moving its dates, so then it's the refill.
func (w *windowView) began() time.Time {
	if w.RefilledAt.After(w.StartsAt) {
		return w.RefilledAt
	}
	return w.StartsAt
}

// pace is the window's use in percent per hour. It's the average since the
// window began when h is nil, when the window is younger than the span, or
// when h covers less than half of the span. h is oldest first.
func (w *windowView) pace(h []sample, now time.Time) float64 {
	began := w.began()
	average := w.UsedPercent / now.Sub(began).Hours()
	span := min(paceSpan, max(paceMinimum, w.ResetsAt.Sub(now)))
	from := now.Add(-span)
	if !began.Before(from) {
		return average
	}
	base := sample{at: now, week: w.UsedPercent}
	for i := len(h) - 1; i >= 0 && !h[i].at.Before(from); i-- {
		if h[i].week < 0 {
			continue
		}
		if h[i].week > base.week+1 {
			break // use fell, so the provider reset the window here
		}
		base = h[i]
	}
	covered := now.Sub(base.at)
	if covered < span/2 {
		return average
	}
	return max(0, w.UsedPercent-base.week) / covered.Hours()
}

// project estimates use at the reset and when the window reaches its gate. h
// is the account's history for a weekly window, and nil for a 5-hour one.
func (w *windowView) project(h []sample, now time.Time, gate float64, minimum time.Duration) {
	if w == nil || !w.Running || w.MissingUse || w.StartsAt.IsZero() || w.Blocked {
		return
	}
	if now.Sub(w.began()) < minimum {
		return
	}
	pace := w.pace(h, now)
	used := w.UsedPercent + pace*w.ResetsAt.Sub(now).Hours()
	unused, rounded := math.Round(max(0, 100-used)), math.Round(pace*1000)/1000
	w.Unused, w.Pace = &unused, &rounded
	if w.UsedPercent < gate && used > gate {
		w.GateAt = now.Add(time.Duration((gate - w.UsedPercent) / pace * float64(time.Hour)))
	}
}

// Only a gate crossing, a window's reset or a banked reset's expiry can change
// the order without a new reading.
// Replay those events with the same tie and held-back rules as the advisor.
func (pr *providerRanking) forecast(cands []candidate, accounts map[string]account, history map[string][]sample, now time.Time, r rules) {
	for _, x := range pr.NotOffered {
		x.Week.project(history[x.ID], now, r.gate7d, time.Hour)
		x.FiveHour.project(nil, now, r.gate5h, 5*time.Minute)
	}
	var events []switchView
	for _, p := range pr.Places {
		add := func(w *windowView, h []sample, name string, gate float64, min time.Duration) {
			w.project(h, now, gate, min)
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
		add(p.Week, history[p.ID], "weekly", r.gate7d, time.Hour)
		add(p.FiveHour, nil, "5-hour", r.gate5h, 5*time.Minute)
		if !p.resetExpiry.IsZero() {
			events = append(events, switchView{At: p.resetExpiry, Account: p.ID, Window: "banked reset"})
		}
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
