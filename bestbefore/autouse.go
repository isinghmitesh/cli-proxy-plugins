package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"time"
)

// With auto_use_resets on, the plugin uses a banked reset as soon as the limit
// it refills is used up, unless it adds more later (useNow). One that is still
// there in its last minutes is used then instead of letting it expire. That
// can't be undone, so each try first reads the account again, and every try for
// one reset has the same request ID.
const (
	// autoUseLead leaves time for several tries before the reset expires.
	autoUseLead = 10 * time.Minute
	// autoUseRetry is the time between tries. Each reads the account's quota.
	// Before the last minutes it doubles with every try, up to autoUseSlowest.
	autoUseRetry   = time.Minute
	autoUseSlowest = time.Hour
	// resetPause is how long after a refill the plugin uses no reset of the
	// account, except in its last minutes. The provider can report the old use
	// for a while, and nobody uses up a week that fast.
	resetPause = 6 * time.Hour
	// maxAutoResults bounds the results kept for the status page.
	maxAutoResults = 20
	// heldRecheck is how old the reading may be that holds a reset back.
	heldRecheck = 3 * time.Minute
)

const (
	claudeProfileURL  = "https://api.anthropic.com/api/oauth/profile"
	claudeResetURL    = "https://api.anthropic.com/api/organizations/%s/reset_rate_limits"
	claudeResetName   = "cedar_ember"
	codexUseResetsURL = codexResetsURL + "/consume"
)

var (
	// Claude Code waits 25 seconds for this answer.
	resetClient   = &http.Client{Timeout: 30 * time.Second}
	claudeOrgID   = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
	claudeGrantID = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)
)

// Why the plugin used a reset.
const (
	whyWeek     = "The week was used up"
	whyModel    = "The model's weekly limit was used up"
	whyExpiring = "It was about to expire"
)

const heldUnusable = "The provider says it can't be used right now"

// autoUse is how far the plugin got with one reset.
type autoUse struct {
	account, label, provider string
	reset                    bankedReset
	tries                    int
	next                     time.Time // no try before this
	sent                     bool      // a request to use it went out
	done                     bool      // it was used
	note                     string    // why it hasn't been used yet
}

// What became of a reset the plugin tried to use.
const (
	autoUsed   = "used"
	autoUnsure = "unsure" // a request went out, but no clear answer came back
	autoLost   = "lost"
)

type autoResult struct {
	At       time.Time `json:"at"`
	Account  string    `json:"account"`
	Label    string    `json:"label"`
	Provider string    `json:"provider"`
	Reset    string    `json:"reset,omitempty"`
	Outcome  string    `json:"outcome"`
	Note     string    `json:"note,omitempty"`
}

// key tells an account's resets apart. The resets of one Claude grant differ
// only in how many were left.
func (r bankedReset) key() string {
	return fmt.Sprintf("%s|%d|%d", r.id, r.left, r.expiresAt.Unix())
}

func autoKey(account, reset string) string { return account + "|" + reset }

// autoUsable reports whether the plugin can use this kind of reset. What a
// Codex reset of another type does isn't known.
func (r bankedReset) autoUsable(provider string) bool {
	if r.expiresAt.IsZero() {
		return false
	}
	switch provider {
	case "claude":
		return claudeGrantID.MatchString(r.id)
	case "codex":
		return r.id != "" && r.weekly
	}
	return false
}

// holdReset says why a reset shouldn't be used now even if it's about to
// expire, or nothing. Claude keeps its weekly reset day, so a refill there
// costs nothing. Codex starts a new week, which can lose more of the old one
// than it adds.
func holdReset(a account, r bankedReset, now time.Time, gate float64) string {
	if now.Before(a.usage.told) {
		return "The provider asked for a pause between requests"
	}
	week, running := effective(a.week, now)
	if a.provider != "codex" {
		short, shortRuns := effective(a.short, now)
		limited := a.blocked && (a.blockedUntil.IsZero() || now.Before(a.blockedUntil)) ||
			running && (week.blocked || week.used >= 100) || shortRuns && (short.blocked || short.used >= 100)
		// Limits of a single model aren't known here. Claude's usable_now says.
		if r.weekly && r.needsLimit && !limited {
			return "It can only be used at a limit, and the account isn't at one"
		}
		return ""
	}
	switch {
	case !week.known || week.missingUse:
		return "The account's weekly use is unknown, so using it could lose quota"
	case !running:
		return "The account already has a full week of quota"
	}
	used := min(1, week.used/100)
	if week.blocked || week.used >= gate {
		used = 1
	}
	if resetWorth(a.provider, used, week.resetAt.Sub(now), weekBurn) <= 0 {
		return "Starting a new week would lose more quota than it adds"
	}
	return ""
}

// useReason says why the plugin should use the i-th of an account's resets now,
// or nothing when it shouldn't. held says what is against using one that is due.
func useReason(a account, i int, now time.Time, gate float64, othersOut bool) (why, held string) {
	r := a.resets.list[i]
	if !r.autoUsable(a.provider) || !r.expiresAt.After(now) || r.startsAt.After(now) {
		return "", ""
	}
	held = holdReset(a, r, now, gate)
	if r.expiresAt.Sub(now) <= autoUseLead {
		if held == "" {
			why = whyExpiring
		}
		return why, held
	}
	week, running := effective(a.week, now)
	if held != "" || !running || a.justRefilled(now) {
		return "", ""
	}
	for _, q := range a.resets.list[:i] {
		if q.kind() == r.kind() && q.autoUsable(a.provider) && !q.unusable && q.expiresAt.After(now) && !q.startsAt.After(now) {
			return "", "" // that one goes first
		}
	}
	switch {
	case r.weekly && a.usedUp(now, gate):
		why = whyWeek
	case r.model != "" && r.modelUsed >= gate:
		why, othersOut = whyModel, true // how much of it the others have left isn't known
	default:
		return "", ""
	}
	switch {
	case !useNow(a.provider, week.resetAt.Sub(now), sameKind(a.resets.list, i), now, othersOut):
		return "", ""
	case r.unusable:
		return "", heldUnusable
	}
	return why, ""
}

// nextAutoUse picks the reset to use now, the soonest to expire. The caller
// holds st.
func nextAutoUse(now time.Time) (next account, reset bankedReset, ok bool) {
	settleAutoUses(now)
	if !st.cfg.autoUse || st.stopped || st.snap == nil || now.Sub(st.snap.fetchedAt) > staleAfter(st.cfg) || st.lastErr != "" {
		return next, reset, false
	}
	for _, id := range st.snap.order {
		a := st.snap.accounts[id]
		if !a.mayCheck() {
			continue
		}
		others := othersOut(st.snap.accounts, id, now, st.cfg.rules.gate7d)
		grants := map[string]bool{}
		for i, r := range a.resets.list {
			// The rest of a Claude grant waits for a reading with one fewer.
			if r.left > 0 {
				if grants[r.id] {
					continue
				}
				grants[r.id] = true
			}
			why, held := useReason(a, i, now, st.cfg.rules.gate7d, others)
			key := autoKey(id, r.key())
			u := st.autoUses[key]
			if why == "" && held == "" {
				if u != nil && !u.sent {
					u.note = "" // what an earlier try ran into is over
				}
				continue
			}
			if u == nil {
				u = &autoUse{account: id, label: a.label, provider: a.provider, reset: r}
				if st.autoUses == nil {
					st.autoUses = map[string]*autoUse{}
				}
				st.autoUses[key] = u
			}
			if u.done || now.Before(u.next) {
				continue
			}
			if held != "" {
				u.note = held
				// Use outside the proxy may have changed an older reading.
				if now.Before(a.usage.told) || now.Sub(a.usage.last) < heldRecheck || now.Sub(a.week.observedAt) < heldRecheck {
					continue
				}
			}
			if !ok || r.expiresAt.Before(reset.expiresAt) {
				next, reset, ok = a, r, true
			}
		}
	}
	return next, reset, ok
}

// settleAutoUses drops the resets that are gone or expired, and keeps what
// became of them. The caller holds st.
func settleAutoUses(now time.Time) {
	for key, u := range st.autoUses {
		expired := !u.reset.expiresAt.After(now)
		var a account
		if st.snap != nil {
			a = st.snap.accounts[u.account]
		}
		listed := slices.ContainsFunc(a.resets.list, func(r bankedReset) bool { return r.key() == u.reset.key() })
		// A used one stays until it expires, in case the provider still lists
		// it. Without a readable list, any other may still be there.
		if !expired && (u.done || listed || a.resets.err != "") {
			continue
		}
		delete(st.autoUses, key)
		switch {
		case u.done:
		case u.sent && !expired:
			u.finish(autoUnsure, "The provider never confirmed it, but no longer lists the reset", now)
		case u.sent:
			u.finish(autoUnsure, "The provider never confirmed it. The last try said: "+u.note, now)
		case expired && st.cfg.autoUse && a.mayCheck():
			u.finish(autoLost, firstNonEmpty(u.note, "There was no time left to use it"), now)
		}
	}
}

// finish keeps a result for the status page. The caller holds st.
func (u *autoUse) finish(outcome, note string, now time.Time) {
	r := autoResult{At: now, Account: u.account, Label: u.label, Provider: u.provider, Reset: u.reset.label, Outcome: outcome, Note: note}
	st.autoResults = append([]autoResult{r}, st.autoResults[:min(len(st.autoResults), maxAutoResults-1)]...)
}

// useReset makes one try at using a reset.
func useReset(ctx context.Context, s settings, a account, r bankedReset) {
	key := autoKey(a.id, r.key())
	// later notes why this try didn't work. The caller holds st.
	later := func(why string, at time.Time) {
		if u := st.autoUses[key]; u != nil {
			now := time.Now()
			wait := min(autoUseRetry<<min(u.tries, 6), autoUseSlowest, max(autoUseRetry, r.expiresAt.Add(-autoUseLead).Sub(now)))
			u.tries++
			u.note, u.next = why, now.Add(wait)
			if at.After(u.next) {
				u.next = at
			}
		}
	}
	fail := func(why string, at time.Time) {
		if ctx.Err() == nil {
			st.Lock()
			later(why, at)
			st.Unlock()
		}
	}

	// Someone may have used it by hand, and the last reading can be old.
	reading, err := fetchUsage(ctx, s, a)
	if ctx.Err() != nil {
		return
	}
	st.Lock()
	current, ok := keepUsage(s, a, reading, err)
	if err == nil && reading.resets.err != "" {
		err = errors.New(reading.resets.err)
	}
	i := slices.IndexFunc(reading.resets.list, func(x bankedReset) bool { return x.key() == r.key() })
	ready, reason := false, ""
	switch {
	case !ok:
	case err != nil:
		later("Couldn't read the account first. "+err.Error(), reading.usage.next)
	case i < 0: // it's gone, so settleAutoUses drops it
	case reading.resets.list[i].unusable:
		later(heldUnusable, time.Time{})
	case (a.provider == "codex" || r.weekly && r.expiresAt.Sub(time.Now()) > autoUseLead) && (!reading.week.known || reading.week.missingUse):
		later("The account's weekly use is unknown, so using it could lose quota", time.Time{})
	default:
		var held string
		now, gate := time.Now(), st.cfg.rules.gate7d
		reason, held = useReason(current, i, now, gate, othersOut(st.snap.accounts, a.id, now, gate))
		if ready = reason != ""; !ready {
			later(held, time.Time{})
		}
	}
	st.Unlock()
	if !ready {
		return
	}

	call, next, err := resetCall(ctx, s, a, r)
	if err != nil {
		fail("Couldn't read the account's organization. "+err.Error(), next)
		return
	}
	st.Lock()
	u := st.autoUses[key]
	// The setting may have been turned off during the reads.
	if u == nil || !st.cfg.autoUse || st.stopped || !r.expiresAt.After(time.Now()) {
		st.Unlock()
		return
	}
	u.sent = true
	st.Unlock()
	body, next, err := apiSend(ctx, resetClient, s, call)
	if err != nil {
		fail("The request to use it failed. "+err.Error(), next)
		return
	}
	used, why := resetAnswer(a.provider, body)
	if !used {
		if why != "" {
			// A clear no, so nothing was used.
			st.Lock()
			u.sent = false
			st.Unlock()
		}
		fail(firstNonEmpty(why, "The provider's answer wasn't readable"), time.Time{})
		return
	}
	st.Lock()
	u.done = true
	u.finish(autoUsed, reason, time.Now())
	if current := st.snap.accounts[a.id]; current.sameCredential(a) {
		current.resets.list = slices.DeleteFunc(slices.Clone(current.resets.list), func(x bankedReset) bool { return x.key() == r.key() })
		current.resets.usedAt = time.Now()
		// Have the worker read the refilled account next.
		current.resets.readAt, current.usage = time.Time{}, usageState{}
		st.snap.accounts[a.id] = current
	}
	st.Unlock()
	clearCooldown(ctx, s, a.authIndex)
}

// resetCall is the request that uses a reset. Its ID comes from the reset, so
// a try after a restart, or by another core with the same account, repeats the
// request instead of making a second one.
func resetCall(ctx context.Context, s settings, a account, r bankedReset) (call map[string]any, next time.Time, err error) {
	url, data := codexUseResetsURL, map[string]string{"redeem_request_id": requestID(r.key()), "credit_id": r.id}
	if a.provider == "claude" {
		var body []byte
		body, next, err = apiCall(ctx, s, a.authIndex, claudeProfileURL, a.headers())
		if err != nil {
			return nil, next, err
		}
		var profile struct {
			Organization struct {
				UUID string `json:"uuid"`
			} `json:"organization"`
		}
		if json.Unmarshal(body, &profile) != nil || !claudeOrgID.MatchString(profile.Organization.UUID) {
			return nil, next, errors.New("The provider returned no organization ID")
		}
		org := profile.Organization.UUID
		url = fmt.Sprintf(claudeResetURL, org)
		data = map[string]string{"program": claudeResetName, "grant_id": r.id, "request_id": requestID(org + "|" + r.key())}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, next, err
	}
	return map[string]any{"auth_index": a.authIndex, "method": "POST", "url": url, "header": a.headers(), "data": string(raw)}, next, nil
}

// requestID is a UUID made from a reset's key.
func requestID(key string) string {
	h := sha256.Sum256([]byte("bestbefore|" + key))
	h[6], h[8] = h[6]&0x0f|0x80, h[8]&0x3f|0x80 // version 8, RFC 9562
	return fmt.Sprintf("%x-%x-%x-%x-%x", h[:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

// resetAnswer reads the provider's answer to a request to use a reset. An
// answer that is neither a yes nor a clear no gives no reason.
func resetAnswer(provider string, body []byte) (used bool, why string) {
	var answer struct {
		Result string `json:"result"` // Claude
		Code   string `json:"code"`   // Codex
	}
	_ = json.Unmarshal(body, &answer)
	code := answer.Code
	if provider == "claude" {
		code = answer.Result
	}
	switch code {
	case "reset", "already_used", "already_redeemed":
		return true, ""
	case "not_limited":
		return false, "It can only be used at a limit, and the account isn't at one"
	case "nothing_to_reset":
		return false, "The provider says there is nothing to refill"
	case "cooldown":
		return false, "The provider wants more time between two resets"
	case "ineligible", "unavailable", "no_credit":
		return false, "The provider says it can't be used"
	}
	return false, ""
}

// clearCooldown has the core offer a refilled account again. Without it, an
// account that hit its limit stays out until its old reset time.
func clearCooldown(ctx context.Context, s settings, authIndex string) {
	key, err := s.managementKey()
	if err != nil {
		return
	}
	body, err := json.Marshal(map[string]string{"auth_index": authIndex})
	if err != nil {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url+"/v0/management/reset-quota", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	if resp, err := httpClient.Do(req); err == nil {
		resp.Body.Close()
	}
}

// autoView is what the status page says about a reset the plugin may use.
type autoView struct {
	at               time.Time
	when, note       string
	early, due, done bool
}

// autoViews lists them by autoKey. The caller holds st.
func autoViews(now time.Time) map[string]autoView {
	out := map[string]autoView{}
	if !st.cfg.autoUse {
		return out
	}
	for id, a := range st.snap.accounts {
		others := othersOut(st.snap.accounts, id, now, st.cfg.rules.gate7d)
		for i, r := range a.resets.list {
			if !a.mayCheck() || !r.autoUsable(a.provider) {
				continue
			}
			key := autoKey(id, r.key())
			why, _ := useReason(a, i, now, st.cfg.rules.gate7d, others)
			v := autoView{at: r.expiresAt.Add(-autoUseLead), early: r.kind() != "", due: why != ""}
			if a.provider == "codex" {
				v.when = "gain"
			} else if r.needsLimit {
				v.when = "limit"
			}
			if u := st.autoUses[key]; u != nil {
				v.note, v.done = u.note, u.done
			}
			out[key] = v
		}
	}
	return out
}

// viewAutoUse adds the plugin's own plans to an account's resets, and leaves
// out the ones it used that the provider still lists. The page says to use a
// reset only when the plugin is about to.
func viewAutoUse(resets []resetView, autos map[string]autoView, id string) []resetView {
	var out []resetView
	for _, v := range resets {
		auto := autos[autoKey(id, v.key)]
		if auto.done {
			continue
		}
		v.AutoAt, v.AutoIf, v.AutoEarly, v.AutoNote = auto.at, auto.when, auto.early, auto.note
		switch {
		case auto.due:
			v.Action = resetUse
		case auto.at.IsZero() || v.Action != resetUse:
		case !v.UseBy.IsZero():
			v.Action = resetBurn
		case !v.WeekFrom.IsZero():
			v.Action = resetSave
		default:
			v.Action = resetOther
		}
		out = append(out, v)
	}
	return out
}
