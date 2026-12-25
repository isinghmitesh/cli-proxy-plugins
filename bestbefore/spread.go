package main

import (
	"math"
	"sort"
	"time"
)

// The weekly forecast assumes that the pace stays the same, and it doesn't. So
// the status page shows a range around it, worked out from how far off this
// same forecast was in the weeks that ended. It is only shown. Routing and the
// automatic use of resets don't read it.
const (
	missStep = 6 * time.Hour                // the distance between two replays
	missLast = int(weekLength/missStep) - 1 // replays per week; there is no pace yet when a week begins
	missTail = 0.1                          // the share of weeks a range leaves out on each side
	missGap  = 90 * time.Minute             // with an older reading the plugin wasn't running
	// missWeeks is how many ended weeks a range needs. The next week is as likely
	// to land in each of the gaps between n sorted misses as outside them, so
	// with fewer than 9 even the widest range holds less than 80%.
	missWeeks = 9
)

// misses has how many points more of the week expired than the forecast said,
// in the weeks that ended. The first list is from missStep before the reset,
// the next from twice that. All accounts are in one list, because one account
// has too few weeks for a range of its own.
type misses [missLast][]float64

// add replays the forecast over a week that ended, each time with only the
// readings there were by then. h is the account's history, oldest first.
func (m *misses) add(w windowRun, h []sample) {
	reset := time.Unix(w.reset, 0)
	week := window{known: true, resetAt: reset, length: weekLength}
	h = h[:sort.Search(len(h), func(i int) bool { return !h[i].at.Before(reset) })]
	refill := lastRefill(h, week, reset.Add(-time.Second))
	for i := range m {
		now := reset.Add(-time.Duration(i+1) * missStep)
		if now.Before(refill) {
			break // the forecast was for quota that a banked reset then replaced
		}
		n := sort.Search(len(h), func(i int) bool { return h[i].at.After(now) })
		if n == 0 || h[n-1].week < 0 || now.Sub(h[n-1].at) > missGap {
			continue
		}
		if h[n-1].week >= 100 {
			continue // nothing was left to forecast, so being right says nothing
		}
		week.used = h[n-1].week
		v := view(week, true)
		v.RefilledAt = refill
		v.project(h[:n], now, 100, time.Hour)
		if v.Unused != nil {
			m[i] = append(m[i], max(0, 100-w.used)-*v.Unused)
		}
	}
}

// spread is a range around a forecast, in points: low is zero or less, and
// high zero or more.
type spread struct{ low, high float64 }

// spreads has the range for each distance in m, up to the first one with too
// few weeks. A range is at least as wide as the ones nearer to the reset, so
// it never grows while a week runs out.
func (m *misses) spreads() []spread {
	var out []spread
	var s spread
	for _, e := range m {
		n := len(e)
		if n < missWeeks {
			break
		}
		sort.Float64s(e)
		at := missTail*float64(n+1) - 1
		k := int(at)
		part := at - float64(k)
		s.low = min(s.low, e[k]+part*(e[k+1]-e[k]))
		s.high = max(s.high, e[n-1-k]-part*(e[n-1-k]-e[n-2-k]))
		out = append(out, s)
	}
	return out
}

// addSpread puts the range around a forecast. At the reset itself the forecast
// can't be off, and between two distances the range is in between.
func (w *windowView) addSpread(list []spread, now time.Time) {
	if w == nil || w.Unused == nil {
		return
	}
	left := min(float64(w.ResetsAt.Sub(now))/float64(missStep), float64(missLast))
	i := max(0, int(math.Ceil(left))-1)
	if i >= len(list) {
		return
	}
	var near spread
	if i > 0 {
		near = list[i-1]
	}
	part := left - float64(i)
	low := *w.Unused + near.low + part*(list[i].low-near.low)
	high := *w.Unused + near.high + part*(list[i].high-near.high)
	low = min(*w.Unused, math.Round(max(0, low)))
	// What is used already can't expire any more.
	high = max(*w.Unused, math.Round(min(100-w.UsedPercent, high)))
	w.UnusedLow, w.UnusedHigh = &low, &high
}

func (pr *providerRanking) addSpreads(list []spread, now time.Time) {
	for _, p := range pr.Places {
		p.Week.addSpread(list, now)
	}
	for _, x := range pr.NotOffered {
		x.Week.addSpread(list, now)
	}
}
