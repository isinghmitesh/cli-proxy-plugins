package main

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"
)

const (
	tickEvery    = 2 * time.Second
	pollEvery    = 15 * time.Second
	sleepGap     = time.Minute      // a pause this long between two ticks means the computer slept
	weekRecheck  = time.Hour        // someone may use a banked reset before the week is over
	planRecheck  = 6 * time.Hour    // the plan may get a 5-hour limit
	queueLasts   = 10 * time.Minute // a request without an account for longer than this doesn't count
	requestLasts = 2 * time.Hour    // nor does one the core never reported as over
	sameWindow   = 10 * time.Minute // providers don't report the same end to the second each time
	keepWindows  = 31 * 24 * time.Hour
	maxBackoff   = time.Hour
	signInRetry  = 15 * time.Minute
	confirmAfter = 75 * time.Second // from a message to the check for its window, and to one more
)

// wallNow drops Go's monotonic clock, which stops while the computer sleeps.
func wallNow() time.Time { return time.Now().Round(0) }

// Who started a window.
const (
	byUse     = "use"     // a real request, through the proxy or not
	byMessage = "message" // this plugin
	byUnknown = "unknown" // it was already running when the plugin first looked
)

// span is one 5-hour window of an account.
type span struct {
	start, end time.Time
	by         string
	sentAt     time.Time // when the message went out, for byMessage
	firstUse   time.Time // the first real request in a window that a message started
	unsaved    bool
}

// tracked is an account and what the plugin knows about it.
type tracked struct {
	account
	listed      bool
	short, week window    // the newest readings from any source
	noShort     bool      // the plan has no 5-hour limit
	checkedAt   time.Time // the last check with the provider that worked
	quietFrom   time.Time // the wait can't have begun before this: the plugin's start, or the computer's wake-up
	lastUse     time.Time
	firstSeen   time.Time
	err         string
	failures    int
	retryAt     time.Time
	sent        time.Time // a message whose window the provider hasn't confirmed yet
	windows     []span    // oldest first
	unsaved     bool
}

type request struct {
	account string // empty while it waits for one
	at      time.Time
}

var st = struct {
	sync.Mutex
	cfg       settings
	accounts  map[string]*tracked
	order     []string
	requests  map[string]request // running and waiting, by request ID
	fetchedAt time.Time
	lastErr   error
	histErr   string
}{accounts: map[string]*tracked{}, requests: map[string]request{}}

// ---------- the decision ----------

type state string

const (
	stateOff     state = "off"      // switched off in the core
	stateNoLimit state = "no_limit" // the plan has no 5-hour limit
	stateRunning state = "running"  // a window is running
	stateWeek    state = "week"     // the week is used up, so a window would be no use
	stateSent    state = "sent"     // a message went out, and the provider hasn't confirmed its window yet
	stateBusy    state = "busy"     // a request is running or waiting for an account
	stateWaiting state = "waiting"  // the window is over, and the account gets time to be used
	stateRetry   state = "retry"    // the last check or message failed
	stateUnknown state = "unknown"  // the plugin doesn't know the account's quota yet
	stateDue     state = "due"      // nobody used it, so a message goes out if the provider agrees
)

type plan struct {
	State state
	At    time.Time // when the plugin looks again, or can send at the earliest
	check bool      // ask the provider now
}

// plan decides what an account needs. busy is true while a request runs on it
// or any request still waits for an account, because it may get this one.
func (t *tracked) plan(now time.Time, wait time.Duration, busy bool) plan {
	retry := now.Before(t.retryAt)
	switch {
	case t.disabled:
		return plan{State: stateOff}
	case t.short.running(now):
		at := t.short.resetAt
		if t.week.usedUp(at) {
			at = t.week.resetAt
		}
		return plan{State: stateRunning, At: at.Add(wait)}
	case t.week.usedUp(now):
		again := t.checkedAt.Add(weekRecheck)
		return plan{State: stateWeek, At: t.week.resetAt.Add(wait), check: !retry && !now.Before(again)}
	case retry:
		return plan{State: stateRetry, At: t.retryAt}
	case t.noShort:
		at := t.checkedAt.Add(planRecheck)
		return plan{State: stateNoLimit, At: at, check: !now.Before(at)}
	case !t.short.known:
		return plan{State: stateUnknown, At: now, check: true}
	case !t.sent.IsZero():
		at := latest(t.sent, t.checkedAt).Add(confirmAfter)
		return plan{State: stateSent, At: at, check: !now.Before(at)}
	case busy:
		return plan{State: stateBusy}
	}
	// The wait starts over with every real request.
	at := latest(t.short.resetAt, t.lastUse, t.quietFrom)
	if t.week.known && !t.week.running(now) {
		at = latest(at, t.week.resetAt)
	}
	if at = at.Add(wait); now.Before(at) {
		return plan{State: stateWaiting, At: at}
	}
	return plan{State: stateDue, At: now, check: true}
}

func latest(times ...time.Time) time.Time {
	var last time.Time
	for _, t := range times {
		if t.After(last) {
			last = t
		}
	}
	return last
}

// busy counts the requests that keep a message back from an account. The
// caller holds st.
func busy(id string, now time.Time) (running, queued int) {
	for _, r := range st.requests {
		age := now.Sub(r.at)
		switch {
		case r.account == "" && age < queueLasts:
			queued++
		case r.account != "" && r.account == id && age < requestLasts:
			running++
		}
	}
	return running, queued
}

// planFor is the plan for an account now. The caller holds st.
func planFor(t *tracked, now time.Time) plan {
	running, queued := busy(t.id, now)
	return t.plan(now, st.cfg.wait, running+queued > 0)
}

// ---------- what the plugin learns ----------

// take keeps the newer of what is known and what r says. The caller holds st.
func (t *tracked) take(r reading, now time.Time) {
	if r.week.known && !r.week.observedAt.Before(t.week.observedAt) {
		t.week = r.week
	}
	if !r.short.known || r.short.observedAt.Before(t.short.observedAt) {
		return
	}
	t.short, t.noShort = r.short, false
	if !r.short.running(now) {
		return
	}
	start, sent := r.short.resetAt.Add(-shortLength), t.sent
	t.sent = time.Time{}
	if n := len(t.windows); n > 0 {
		last := &t.windows[n-1]
		if d := r.short.resetAt.Sub(last.end); d < sameWindow {
			// The same window, or one the provider ended early.
			if d <= -sameWindow {
				last.end, last.unsaved = r.short.resetAt, true
			}
			return
		}
		// A banked reset ends a window and starts the next.
		if last.end.After(start) {
			last.end, last.unsaved = start, true
		}
	}
	w := span{start: start, end: r.short.resetAt, by: byUse, unsaved: true}
	switch {
	case !sent.IsZero() && sent.Sub(start).Abs() <= sameWindow:
		w.by, w.sentAt = byMessage, sent
	case start.Before(t.firstSeen):
		w.by = byUnknown
	}
	t.windows = append(t.windows, w)
}

// used notes a real request on the account. The caller holds st.
func (t *tracked) used(at time.Time) {
	if at.After(t.lastUse) {
		t.lastUse, t.unsaved = at, true
	}
	for i := range t.windows {
		w := &t.windows[i]
		if w.by == byMessage && at.After(w.sentAt) && at.Before(w.end) && (w.firstUse.IsZero() || at.Before(w.firstUse)) {
			w.firstUse, w.unsaved = at, true
		}
	}
}

func (t *tracked) fail(err error, now time.Time) {
	t.err = err.Error()
	wait := min(time.Minute<<min(t.failures, 6), maxBackoff)
	t.failures++
	var r *refusal
	if errors.As(err, &r) {
		t.take(r.quota, now)
		if r.status == http.StatusUnauthorized || r.status == http.StatusForbidden {
			wait = max(wait, signInRetry)
		}
		t.retryAt = r.retryAt
	}
	t.retryAt = latest(t.retryAt, now.Add(wait))
}

func (t *tracked) succeed() { t.err, t.failures, t.retryAt = "", 0, time.Time{} }

// ---------- the loop ----------

// poll reads the core's account list. No provider is asked.
func poll(ctx context.Context, s settings) bool {
	list, err := listAccounts(ctx, s)
	if ctx.Err() != nil {
		return false
	}
	now := wallNow()
	st.Lock()
	defer st.Unlock()
	if err != nil {
		st.lastErr = err
		return false
	}
	st.lastErr, st.fetchedAt = nil, now
	keepList(list, now)
	return true
}

func lastPollErr() error {
	st.Lock()
	defer st.Unlock()
	return st.lastErr
}

// keepList takes over a fresh account list. The caller holds st.
func keepList(list []account, now time.Time) {
	for _, t := range st.accounts {
		t.listed = false
	}
	st.order = st.order[:0]
	for _, a := range list {
		t := st.accounts[a.id]
		if t == nil {
			t = &tracked{firstSeen: now, unsaved: true}
			st.accounts[a.id] = t
		}
		// Another sign-in under the same ID has its own quota.
		if t.authIndex != "" && (t.authIndex != a.authIndex || t.accountID != a.accountID) {
			t.short, t.week, t.noShort, t.checkedAt = window{}, window{}, false, time.Time{}
			t.succeed()
		}
		if t.quietFrom.IsZero() || (t.disabled && !a.disabled) {
			t.quietFrom = now
		}
		if t.label != a.label || t.provider != a.provider {
			t.unsaved = true
		}
		t.account, t.listed = a, true
		st.order = append(st.order, a.id)
		t.take(a.quota, now)
		if !a.usedAt.IsZero() {
			t.used(a.usedAt)
		}
	}
}

// nextCheck picks an account whose plan asks for the provider.
func nextCheck(now time.Time) string {
	st.Lock()
	defer st.Unlock()
	if st.lastErr != nil || st.fetchedAt.IsZero() {
		return ""
	}
	for _, id := range st.order {
		if planFor(st.accounts[id], now).check {
			return id
		}
	}
	return ""
}

var errNoWindow = errors.New("The provider answered the message but started no window")

// act checks one account with its provider, and sends the message if that
// shows that no window is running and still nobody uses the account. After a
// message it only checks whether the window started.
func act(ctx context.Context, s settings, id string) {
	if !poll(ctx, s) {
		return
	}
	st.Lock()
	t := st.accounts[id]
	if !t.listed || !planFor(t, wallNow()).check {
		st.Unlock()
		return
	}
	a := t.account
	st.Unlock()

	r, err := readUsage(ctx, s, a)
	if ctx.Err() != nil {
		return
	}
	now := wallNow()
	st.Lock()
	if err == nil {
		t.checkedAt, t.noShort = now, !r.short.known
		t.take(r, now)
		if !t.sent.IsZero() {
			if now.Sub(t.sent) >= 2*confirmAfter {
				t.sent = time.Time{}
				t.fail(errNoWindow, now)
			}
			st.Unlock()
			return
		}
		if p := planFor(t, now); p.State != stateDue {
			t.succeed()
			st.Unlock()
			return
		}
		if r.refused {
			err = errors.New("The provider says that the account is at a limit")
		}
	}
	if err != nil {
		t.fail(err, now)
		st.Unlock()
		return
	}
	st.Unlock()

	r, err = sendMessage(ctx, s, a)
	now = wallNow()
	st.Lock()
	defer st.Unlock()
	if err != nil {
		if ctx.Err() == nil {
			t.fail(err, now)
		}
		return
	}
	// The answer names a reset 5 hours from now even when no window started,
	// so only the next check tells. The failures count until then.
	t.err, t.retryAt, t.sent = "", time.Time{}, now
	r.short = window{}
	t.take(r, now)
}

var loop struct {
	sync.Mutex
	cfg  settings
	stop context.CancelFunc // nil when no loop runs
	done chan struct{}
}

// stopWait is how long a stop waits for the loop to end. The core holds new
// sessions back while it swaps versions, for up to 10 seconds.
const stopWait = 5 * time.Second

func startLoop(s settings) {
	loop.Lock()
	defer loop.Unlock()
	if loop.stop != nil && loop.cfg == s {
		return
	}
	stopLocked()
	ctx, cancel := context.WithCancel(context.Background())
	loop.cfg, loop.stop, loop.done = s, cancel, make(chan struct{})
	go run(ctx, s, loop.done)
}

func stopLoop() {
	loop.Lock()
	defer loop.Unlock()
	stopLocked()
}

func stopLocked() {
	if loop.stop == nil {
		return
	}
	loop.stop()
	loop.stop = nil
	select {
	case <-loop.done:
	case <-time.After(stopWait):
	}
}

func run(ctx context.Context, s settings, done chan<- struct{}) {
	defer close(done)
	h := openHistory(s.historyFile)
	defer h.close()
	var next time.Time // poll
	last := wallNow()
	for {
		now := wallNow()
		if now.Sub(last) > sleepGap {
			woke(now)
			next = now
		}
		if !now.Before(next) {
			next = now.Add(pollEvery)
			// The core starts its HTTP server after its plugins, so the first
			// reads fail.
			if !poll(ctx, s) && errors.Is(lastPollErr(), errNoAnswer) {
				next = now
			}
		}
		if id := nextCheck(wallNow()); id != "" {
			act(ctx, s, id)
		}
		forget(wallNow())
		h.save()
		last = wallNow()
		select {
		case <-ctx.Done():
			return
		case <-time.After(tickEvery):
		}
	}
}

// woke starts every wait over after the computer slept, because whoever woke
// it may be about to use an account.
func woke(now time.Time) {
	st.Lock()
	defer st.Unlock()
	for _, t := range st.accounts {
		t.quietFrom = now
	}
}

// forget drops what no decision and no view needs. The database keeps every window.
func forget(now time.Time) {
	st.Lock()
	defer st.Unlock()
	for id, r := range st.requests {
		if now.Sub(r.at) > requestLasts {
			delete(st.requests, id)
		}
	}
	for _, t := range st.accounts {
		for len(t.windows) > 1 && !t.windows[0].unsaved && now.Sub(t.windows[0].end) > keepWindows {
			t.windows = t.windows[1:]
		}
	}
}
