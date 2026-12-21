package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// History covers 7 days: one sample per historyStep for the last day, which
// the 5-hour charts draw, and the last sample in each historyCoarse span
// before that. history_file keeps it across core restarts.
const (
	historySpan   = 7 * 24 * time.Hour
	historyFine   = 24 * time.Hour
	historyStep   = 10 * time.Minute
	historyCoarse = 30 * time.Minute
)

// sample is an account's use at one quota read. A negative value means the
// window was unknown.
type sample struct {
	at          time.Time
	week, short float64
}

// recordHistory adds a quota read to each account's history. A read in the
// same step as the previous sample replaces it, so the newest sample is
// always the latest read. It reports whether a sample was added or an
// account's history dropped, which is when the history file needs writing.
// The caller holds st.
func recordHistory(snap *snapshot) bool {
	if st.history == nil {
		st.history = map[string][]sample{}
	}
	now := snap.fetchedAt
	changed := false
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
			changed = true
		}
		st.history[id] = thin(h, now)
	}
	for id := range st.history {
		if _, ok := snap.accounts[id]; !ok {
			delete(st.history, id)
			changed = true
		}
	}
	return changed
}

// thin drops samples older than historySpan and keeps only the last sample
// in each historyCoarse span among those older than historyFine. h is
// oldest first, and thin reuses its array.
func thin(h []sample, now time.Time) []sample {
	out := h[:0]
	for i, s := range h {
		age := now.Sub(s.at)
		if age > historySpan {
			continue
		}
		if age > historyFine && i+1 < len(h) && h[i+1].at.Truncate(historyCoarse).Equal(s.at.Truncate(historyCoarse)) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// usedAt is a window's use at a time: unknown is -1, and a window whose
// reset time has passed is empty.
func usedAt(w window, now time.Time) float64 {
	w, _ = effective(w, now)
	if !w.known || w.missingUse {
		return -1
	}
	return math.Round(w.used*10) / 10
}

// historyOf is an account's history as the ranking API and the history file
// write it: [unix seconds, weekly %, 5-hour %], null when unknown. The
// caller holds st.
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

// openHistory loads the history file when the config names a new one: at
// startup, or when a reload changes history_file. Samples already in memory
// are newer, so the file only adds what came before them. Writes go to the
// same file from then on.
func openHistory(path string, now time.Time) {
	st.Lock()
	same := st.historyOpen && path == st.historyPath
	st.Unlock()
	if same {
		return
	}
	var saved map[string][]sample
	var err error
	if path != "" {
		saved, err = loadHistory(path, now)
	}
	st.Lock()
	defer st.Unlock()
	st.historyOpen, st.historyPath, st.historyErr = true, path, ""
	if err != nil {
		st.historyErr = err.Error()
	}
	if st.history == nil {
		st.history = map[string][]sample{}
	}
	for id, old := range saved {
		h := st.history[id]
		if len(h) > 0 {
			first := h[0].at.Truncate(historyStep)
			old = old[:sort.Search(len(old), func(i int) bool { return !old[i].at.Before(first) })]
		}
		st.history[id] = thin(append(old, h...), now)
	}
}

// loadHistory reads a history file, keeping what thin keeps. A missing file
// is an empty history.
func loadHistory(path string, now time.Time) (map[string][]sample, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Accounts map[string][][]*float64 `json:"accounts"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	out := make(map[string][]sample, len(f.Accounts))
	for id, rows := range f.Accounts {
		var h []sample
		for _, r := range rows {
			if len(r) == 3 && r[0] != nil {
				h = append(h, sample{at: time.Unix(int64(*r[0]), 0), week: orUnknown(r[1]), short: orUnknown(r[2])})
			}
		}
		sort.SliceStable(h, func(i, j int) bool { return h[i].at.Before(h[j].at) })
		if h = thin(h, now); len(h) > 0 {
			out[id] = h
		}
	}
	return out, nil
}

func orUnknown(v *float64) float64 {
	if v == nil || *v < 0 {
		return -1
	}
	return *v
}

// One history file write at a time.
var historyWrite sync.Mutex

// saveHistory writes the history file. The poller calls it when a sample is
// added, and shutdown calls it so the newest read, which replaces itself
// until the next step, survives a restart.
func saveHistory() {
	st.Lock()
	path, accounts := st.historyPath, make(map[string][][]any, len(st.history))
	for id := range st.history {
		if h := historyOf(id); h != nil {
			accounts[id] = h
		}
	}
	st.Unlock()
	if path == "" {
		return
	}
	raw, err := json.Marshal(map[string]any{"accounts": accounts})
	if err == nil {
		historyWrite.Lock()
		err = replaceFile(path, raw)
		historyWrite.Unlock()
	}
	st.Lock()
	st.historyErr = ""
	if err != nil {
		st.historyErr = err.Error()
	}
	st.Unlock()
}

// replaceFile writes a temporary file beside path and renames it over path,
// so a crash leaves the old file or the new one.
func replaceFile(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	err := os.WriteFile(tmp, raw, 0o600)
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}
