package main

import (
	"math"
	"net/url"
	"strconv"
	"time"
)

var ranges = map[string]time.Duration{"24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour, "30d": 30 * 24 * time.Hour}

// maxWindow is the longest time a report covers, in seconds: a month, with room
// for the hour a clock change adds.
const maxWindow = 32 * 24 * 3600

// window is the time a report covers. An hour counts if it starts inside, the
// same rule the page's charts use, so the totals add up to the bars and two
// windows side by side share nothing.
type window struct {
	rng        string // 24h, 7d or 30d from a page older than 0.5.0. Empty with from and to
	from, to   int64  // Unix seconds, as the page asked. A range has no to
	start, end int64  // the first hour that counts, and the first after them (Unix time / 3600)
	live       bool   // it has the current hour, so nothing in the records comes after it
}

// badWindow is what is wrong with from or to, in words for people.
type badWindow string

func (e badWindow) Error() string { return string(e) }

// windowOf reads the time from a request. The browser works out from and to,
// because only it knows the viewer's midnights.
func windowOf(q url.Values, now time.Time) (window, error) {
	if !q.Has("from") && !q.Has("to") {
		return rangeWindow(q, now), nil
	}
	from, errFrom := strconv.ParseInt(q.Get("from"), 10, 64)
	to, errTo := strconv.ParseInt(q.Get("to"), 10, 64)
	switch {
	case errFrom != nil || errTo != nil || from < 0:
		return window{}, badWindow("from and to must both be times in Unix seconds")
	case from > now.Unix():
		return window{}, badWindow("from is in the future")
	case to <= from:
		return window{}, badWindow("to must be later than from")
	case to > from+maxWindow:
		return window{}, badWindow("from and to can be at most 32 days apart")
	}
	w := window{from: from, to: to, start: hourAfter(from), end: hourAfter(to)}
	w.live = w.end > now.Unix()/3600
	return w, nil
}

// rangeWindow is the window of a page older than 0.5.0. range is 24h, 7d or
// 30d, and anything else counts as 24h.
func rangeWindow(q url.Values, now time.Time) window {
	rng := q.Get("range")
	if _, ok := ranges[rng]; !ok {
		rng = "24h"
	}
	from := rangeStart(rng, now, q.Get("tz")).Unix()
	return window{rng: rng, from: from, start: hourAfter(from), end: math.MaxInt64, live: true}
}

// hourAfter is the first hour that starts at t or later.
func hourAfter(t int64) int64 { return (t + 3599) / 3600 }

func (w window) has(hour int64) bool { return hour >= w.start && hour < w.end }

// firstSecond is the earliest time a request can have for its chat to count.
// Ranges have always counted chats from the exact start, although their first
// hour may begin half an hour later.
func (w window) firstSecond() int64 {
	if w.rng != "" {
		return w.from
	}
	return w.start * 3600
}

// before is the window of the same length that ends where w starts.
func (w window) before() window {
	from := w.from - (w.to - w.from)
	return window{from: from, to: w.from, start: hourAfter(from), end: w.start}
}

// rangeStart is where a range begins. 24h starts on the hour 23 hours before
// the current one. 7d and 30d start at the viewer's local midnight 6 or 29 days
// ago; tz is the viewer's offset east of UTC in minutes.
func rangeStart(rng string, now time.Time, tz string) time.Time {
	if rng == "24h" {
		return time.Unix((now.Unix()/3600-23)*3600, 0)
	}
	off, err := strconv.Atoi(tz)
	if err != nil || off < -14*60 || off > 14*60 {
		off = 0
	}
	days := int64(ranges[rng] / (24 * time.Hour))
	local := now.Unix() + int64(off)*60
	midnight := local - local%86400
	return time.Unix(midnight-(days-1)*86400-int64(off)*60, 0)
}
