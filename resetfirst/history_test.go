package main

import (
	"fmt"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	t0 := at("Dec 19 20:00")
	snap := func(now time.Time, as ...account) *snapshot {
		s := &snapshot{fetchedAt: now, accounts: map[string]account{}}
		for _, a := range as {
			s.accounts[a.id] = a
		}
		return s
	}
	a := func(week, short float64) account {
		return account{id: "a", provider: "claude",
			week:  window{known: true, used: week, resetAt: t0.Add(48 * time.Hour), length: weekLength},
			short: window{known: true, used: short, resetAt: t0.Add(2 * time.Hour), length: shortLength}}
	}
	show := func(id string) string { return fmt.Sprint(historyOf(id)) }

	st.Lock()
	defer st.Unlock()
	st.history = nil
	recordHistory(snap(t0, a(10, 5), account{id: "n", provider: "xai"}))
	recordHistory(snap(t0.Add(time.Minute), a(11, 6)))
	recordHistory(snap(t0.Add(15*time.Minute), a(12, 7)))
	want := fmt.Sprint([][]any{{t0.Add(time.Minute).Unix(), 11.0, 6.0}, {t0.Add(15 * time.Minute).Unix(), 12.0, 7.0}})
	if got := show("a"); got != want {
		t.Errorf("a read in the same step replaces the last sample:\n got %s\nwant %s", got, want)
	}
	if historyOf("n") != nil {
		t.Errorf("an account without quota data has no history: %v", historyOf("n"))
	}

	// The 5-hour window reset at t0+2h, so at t0+3h it is empty. A window
	// the provider never reported is null.
	b := a(20, 50)
	b.week = window{}
	recordHistory(snap(t0.Add(3*time.Hour), b))
	h := historyOf("a")
	if last := h[len(h)-1]; last[1] != nil || last[2] != 0.0 {
		t.Errorf("unknown weekly and a reset 5-hour window: %v", last)
	}

	// Samples older than a day are dropped.
	recordHistory(snap(t0.Add(25*time.Hour), a(30, 1)))
	if h := historyOf("a"); len(h) != 2 || h[0][0] != t0.Add(3*time.Hour).Unix() {
		t.Errorf("samples older than a day: %v", h)
	}

	// An account the core no longer lists loses its history.
	c := a(1, 1)
	c.id = "c"
	recordHistory(snap(t0.Add(26*time.Hour), c))
	if historyOf("a") != nil || len(historyOf("c")) != 1 {
		t.Errorf("removed account: a %v, c %v", historyOf("a"), historyOf("c"))
	}
}

func TestWindowStart(t *testing.T) {
	w := window{known: true, used: 40, resetAt: at("Dec 21 16:30"), length: weekLength}
	if v := view(w, true); !v.StartsAt.Equal(at("Dec 14 16:30")) {
		t.Errorf("a running weekly window starts a week before its reset: %v", v.StartsAt)
	}
	w.length = 0
	if v := view(w, true); !v.StartsAt.IsZero() {
		t.Errorf("a window of unknown length has no start: %v", v.StartsAt)
	}
}
