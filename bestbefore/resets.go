package main

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"sort"
	"strings"
	"time"
)

// Providers bank limit resets on an account: one-time refills the owner uses
// before they expire. The two providers refill differently, and that decides
// when a reset is worth the most.
//
//   - Claude refills the week but keeps its weekly reset day, so a refill has
//     to be used up before that day. "Your weekly limits still reset on their
//     usual day and time": support.claude.com/en/articles/17007452
//   - Codex starts a new week, so a reset gains whatever time the old week had
//     left. "The new schedule replaces the old one":
//     help.openai.com/en/articles/20001498
//
// Both pay the most once the week is used up. The timing is fixed here on
// purpose and has no settings.
const (
	// weekBurn is the least time a full weekly quota takes to use up.
	// Accounts measured in December 2026 needed 6 to 8 full 5-hour windows,
	// 32 to 40 hours. The 90% gate on each window makes that about 48.
	weekBurn = 48 * time.Hour
	// resetMinWorth is the least share of a week a reset has to be able to
	// add before it changes the account order.
	resetMinWorth = 0.1
	// weekLasts is how long a week's quota is taken to last when a reset is
	// weighed against the next week. In simulations of uneven demand five days
	// did as well as each account's own pace.
	weekLasts = 5 * 24 * time.Hour
	// resetLead is how long before the best moment the page says to use a
	// reset, because its owner has to do it by hand.
	resetLead = 3 * time.Hour
	// resetRefresh is how often resets are reread on an account whose headers
	// keep its quota fresh.
	resetRefresh = 30 * time.Minute
	// refillDrop is how many points use has to fall in a running window to
	// count as a refill. Rounding moves it by a point or so.
	refillDrop = 5
	// maxResets bounds what one response can add to an account.
	maxResets = 20
)

// bankedReset is one unused limit reset.
type bankedReset struct {
	label      string
	startsAt   time.Time // when it can first be used; zero for now
	expiresAt  time.Time // zero when the provider gave no expiry
	weekly     bool      // refills the whole weekly window, not just one model's or the 5-hour one
	needsLimit bool      // can only be used at a limit
	id         string    // the provider's name for it; Claude's covers all the resets of one grant
	left       int       // how many of the grant were left, counting this one; 0 for Codex
	unusable   bool      // the provider said it can't be used now
	model      string    // Claude's name for the weekly limit of one model it refills, instead of the whole week
	modelUsed  float64   // percent of that limit
}

// kind tells apart what a reset refills. It's empty for the 5-hour window alone.
func (r bankedReset) kind() string {
	if r.weekly {
		return "week"
	}
	return r.model
}

// resetState is what the last provider check said about an account's resets.
type resetState struct {
	list   []bankedReset // soonest expiry first, unknown expiries last
	readAt time.Time
	err    string
	usedAt time.Time // when one was last used, by the plugin or by hand
}

// first is the index of the account's next reset of a kind that can be used
// now, or -1.
func (a account) first(kind string, now time.Time) int {
	return slices.IndexFunc(a.resets.list, func(r bankedReset) bool {
		return r.kind() == kind && !r.unusable && !r.startsAt.After(now) && (r.expiresAt.IsZero() || r.expiresAt.After(now))
	})
}

func (s *resetState) sort() {
	sort.SliceStable(s.list, func(i, j int) bool { return deadline(s.list[i].expiresAt) < deadline(s.list[j].expiresAt) })
	s.list = s.list[:min(len(s.list), maxResets)]
}

// parseClaudeResets reads the cedar_ember block of Claude's usage response.
func parseClaudeResets(raw json.RawMessage) []bankedReset {
	var data struct {
		Eligible bool `json:"eligible"`
		Grants   []struct {
			ID         string    `json:"id"`
			Label      string    `json:"label"`
			Left       int       `json:"resets_left"`
			StartsAt   time.Time `json:"starts_at"`
			EndsAt     time.Time `json:"ends_at"`
			Clears     []string  `json:"clears"`
			Paused     bool      `json:"paused"`
			NeedsLimit bool      `json:"use_requires_limit"`
			Usable     *bool     `json:"usable_now"`

			Used json.RawMessage `json:"percent_used"` // by limit
		} `json:"grants"`
	}
	if json.Unmarshal(raw, &data) != nil || !data.Eligible {
		return nil
	}
	var out []bankedReset
	for _, g := range data.Grants {
		if g.Paused {
			continue
		}
		r := bankedReset{label: g.Label, startsAt: g.StartsAt, expiresAt: g.EndsAt, weekly: slices.Contains(g.Clears, "seven_day"), needsLimit: g.NeedsLimit, id: g.ID, unusable: g.Usable != nil && !*g.Usable}
		if i := slices.IndexFunc(g.Clears, func(c string) bool { return strings.HasPrefix(c, "seven_day_") }); i >= 0 && !r.weekly {
			var used map[string]json.Number
			_ = json.Unmarshal(g.Used, &used)
			r.model = g.Clears[i]
			r.modelUsed, _ = number(used[r.model].String())
		}
		for i := range min(g.Left, maxResets) {
			r.left = g.Left - i
			out = append(out, r)
		}
	}
	return out
}

// parseCodexResets reads Codex's rate-limit-reset-credits response. Its
// usage response has only the count.
func parseCodexResets(body []byte) ([]bankedReset, error) {
	var data struct {
		Credits *[]struct {
			ID        string     `json:"id"`
			Type      string     `json:"reset_type"`
			Supported *bool      `json:"is_supported_by_plan"`
			Status    string     `json:"status"`
			ExpiresAt *time.Time `json:"expires_at"`
			Title     string     `json:"title"`
		} `json:"credits"`
	}
	if json.Unmarshal(body, &data) != nil || data.Credits == nil {
		return nil, errors.New("The provider returned no readable list of resets")
	}
	var out []bankedReset
	for _, c := range *data.Credits {
		if c.Status != "available" || c.Supported != nil && !*c.Supported {
			continue
		}
		r := bankedReset{label: c.Title, weekly: c.Type == "codex_rate_limits", id: c.ID}
		if c.ExpiresAt != nil {
			r.expiresAt = *c.ExpiresAt
		}
		out = append(out, r)
	}
	return out, nil
}

// refilled reports whether use fell between two readings of a window that
// was still running at the second one, which only a reset does.
func refilled(before, after window) bool {
	return before.known && after.known && !before.missingUse && !after.missingUse &&
		after.observedAt.After(before.observedAt) && before.resetAt.After(after.observedAt) &&
		after.used <= before.used-refillDrop
}

// burned is the share of a week's quota that is used in d, when a full one
// lasts for lasts.
func burned(d, lasts time.Duration) float64 {
	return max(0, min(1, float64(d)/float64(lasts)))
}

// resetWorth is how much of a week's quota a reset adds when it is used with
// left to go until the weekly reset. used is 0 to 1. Either way the unused
// quota that could still have been used in the old week is lost.
func resetWorth(provider string, used float64, left, lasts time.Duration) float64 {
	lost := min(1-used, burned(left, lasts))
	if provider == "codex" {
		return float64(left)/float64(weekLength) - lost
	}
	return burned(left, lasts) - lost
}

// due says why an account's i-th reset should be used now, or nothing when it
// should wait. It's due once the limit it refills is used up.
func (a account) due(i int, now time.Time, gate float64, othersOut bool) (why string) {
	r := a.resets.list[i]
	week, running := effective(a.week, now)
	first := a.first(r.kind(), now)
	if !running || first >= 0 && first != i || r.startsAt.After(now) || a.justRefilled(now) {
		return ""
	}
	switch {
	case r.weekly && a.usedUp(now, gate):
		why = whyWeek
	case r.model != "" && r.modelUsed >= gate:
		why, othersOut = whyModel, true // how much of it the others have left isn't known
	default:
		return ""
	}
	if !useNow(a.provider, week.resetAt.Sub(now), sameKind(a.resets.list, i), now, othersOut) {
		return ""
	}
	return why
}

// useNow reports whether an account that ran out should use the first of these
// resets now. They refill the same limit, soonest expiry first, and left is the
// time to the weekly reset. Waiting only pays when the first one can add more
// in the week after that. One that is good for even longer isn't needed while
// another account has quota.
func useNow(provider string, left time.Duration, resets []bankedReset, now time.Time, othersOut bool) bool {
	if end := resets[0].expiresAt; !othersOut && (end.IsZero() || end.Sub(now) > left+weekLength) {
		return false
	}
	// room is how far into the next week the first can wait. Every later one
	// needs a week's quota used up before its own turn.
	room := time.Duration(math.MaxInt64)
	for i, r := range resets {
		if !r.expiresAt.IsZero() {
			room = min(room, r.expiresAt.Sub(now)-left-time.Duration(i)*weekLasts)
		}
	}
	if room <= 0 {
		return true
	}
	wait := min(room, weekLasts)
	return resetWorth(provider, 1, left, weekLasts) >= resetWorth(provider, burned(wait, weekLasts), weekLength-wait, weekLasts)
}

// sameKind lists the i-th reset and the later ones that refill the same limit.
func sameKind(resets []bankedReset, i int) []bankedReset {
	return slices.DeleteFunc(slices.Clone(resets[i:]), func(r bankedReset) bool { return r.kind() != resets[i].kind() })
}

// useUpBy is when the running week's quota should be used up so that these
// resets, soonest expiry first, are all worth the most. Each refill before
// the last needs weekBurn to be used up in turn.
func useUpBy(provider string, week time.Time, resets []bankedReset) time.Time {
	var by time.Time
	if provider != "codex" {
		by = week
	}
	for _, r := range slices.Backward(resets) {
		if !by.IsZero() {
			by = by.Add(-weekBurn)
		}
		if by.IsZero() || r.expiresAt.Before(by) {
			by = r.expiresAt
		}
	}
	if by.After(week) {
		return week
	}
	return by
}

// resetPlan is how an account's banked resets bear on its running week.
type resetPlan struct {
	week  time.Time     // the weekly reset, or a week from now with no window running
	now   []bankedReset // the resets this week is the last good one for
	by    time.Time     // when to have this week's quota used up; zero when no reset sets a deadline
	worth float64       // the most the first of them can add, 0 to 1
}

// planResets decides which resets to use in the running week. A reset
// belongs to this week when less than weekBurn is left to use up the next
// one before it expires. Any other is saved: the account goes at its normal
// pace until the last week that has room for it.
func planResets(provider string, week window, running bool, resets []bankedReset, now time.Time) resetPlan {
	p := resetPlan{week: week.resetAt}
	if !week.known {
		return p
	}
	if !running {
		p.week = now.Add(weekLength)
	}
	for _, r := range resets {
		if r.weekly && r.expiresAt.After(now) && r.startsAt.Before(p.week) && !r.expiresAt.After(p.week.Add(weekBurn)) {
			p.now = append(p.now, r)
		}
	}
	used := min(1, week.used/100)
	// A reset that can't be worth much even at full speed doesn't move the
	// account. The next one still can.
	for ; len(p.now) > 0; p.now = p.now[1:] {
		by := useUpBy(provider, p.week, p.now)
		at := now.Add(time.Duration((1 - used) * float64(weekBurn)))
		if at.After(by) {
			at = by
		}
		if at.Before(now) {
			at = now
		}
		p.worth = resetWorth(provider, min(1, used+burned(at.Sub(now), weekBurn)), p.week.Sub(at), weekBurn)
		if p.worth >= resetMinWorth {
			if by.Before(p.week) {
				p.by = by
			}
			return p
		}
	}
	p.worth = 0
	return p
}

// What to do with a reset, as the ranking API and the status page say it.
const (
	resetUse   = "use"    // use it now
	resetBurn  = "burn"   // use up this week's quota first
	resetSave  = "save"   // keep it for a later week
	resetLow   = "low"    // it can't add much before it expires
	resetOther = "scoped" // it refills one model or the 5-hour window, so it doesn't affect the order
)

type resetView struct {
	Label     string    `json:"label,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitzero"`
	Action    string    `json:"action"`
	UseBy     time.Time `json:"use_by,omitzero"`              // burn, and use before the week is used up: the best moment
	Worth     *float64  `json:"worth_percent,omitempty"`      // percent of a week it adds if used now
	BestWorth *float64  `json:"best_worth_percent,omitempty"` // the most it can add, with this week used up at full speed
	WeekFrom  time.Time `json:"best_week_from,omitzero"`      // save: the week to use it in
	WeekTo    time.Time `json:"best_week_to,omitzero"`
	AutoAt    time.Time `json:"auto_at,omitzero"`     // when the plugin starts trying to use it by itself, before it expires
	AutoIf    string    `json:"auto_if,omitempty"`    // what has to hold then: gain or limit
	AutoEarly bool      `json:"auto_early,omitempty"` // it can be used sooner, once the limit it refills is used up
	AutoNote  string    `json:"auto_note,omitempty"`  // why the plugin couldn't use it yet
	key       string
}

// viewResets says what to do with each of an account's resets.
func viewResets(a account, p resetPlan, now time.Time, gate float64, othersOut bool) []resetView {
	var out []resetView
	week, running := effective(a.week, now)
	left := week.resetAt.Sub(now)
	percent := func(v float64) *float64 {
		v = math.Round(max(0, v) * 100)
		return &v
	}
	atGate := running && (week.blocked || week.used >= gate)
	worth := 0.0
	known := week.known && !week.missingUse && running
	if known {
		used := week.used / 100
		if atGate {
			used = 1
		}
		worth = resetWorth(a.provider, min(1, used), left, weekBurn)
	}
	next := true // only the first weekly reset can be the one to use now
	for i, r := range a.resets.list {
		if !r.expiresAt.IsZero() && !r.expiresAt.After(now) {
			continue
		}
		v := resetView{Label: r.label, ExpiresAt: r.expiresAt, Action: resetOther, key: r.key()}
		due := a.due(i, now, gate, othersOut) != ""
		if !r.weekly {
			if due {
				v.Action = resetUse
			}
			out = append(out, v)
			continue
		}
		usable := next && !r.startsAt.After(now) && (atGate || !r.needsLimit)
		if known && next {
			v.Worth = percent(worth)
		}
		// With the week used up, one that isn't due adds more in a later week.
		later := usable && atGate && (r.expiresAt.IsZero() || r.expiresAt.After(week.resetAt))
		i := slices.Index(p.now, r)
		switch {
		case due:
			v.Action, v.BestWorth = resetUse, v.Worth
		case i >= 0 && !later:
			v.Action, v.UseBy = resetBurn, useUpBy(a.provider, p.week, p.now[i:])
			if i == 0 {
				v.BestWorth = percent(p.worth)
			}
			if usable && !atGate && worth >= resetMinWorth && !now.Before(v.UseBy.Add(-resetLead)) {
				v.Action = resetUse
			}
		case !later && !r.expiresAt.IsZero() && !r.expiresAt.After(p.week.Add(weekBurn)):
			v.Action = resetLow
		default:
			v.Action = resetSave
			if !r.expiresAt.IsZero() {
				v.WeekFrom, v.WeekTo = bestWeek(a.provider, p.week, r.expiresAt)
			}
		}
		next = next && (r.unusable || r.startsAt.After(now))
		out = append(out, v)
	}
	return out
}

// bestWeek is the week a saved reset is worth the most in. week is the next
// weekly reset, at least weekBurn before expiry.
func bestWeek(provider string, week, expiry time.Time) (from, to time.Time) {
	if provider == "codex" {
		// Each reset moves the later weeks, so count back from the expiry.
		from = expiry.Add(-weekLength)
		if from.Before(week) {
			from = week
		}
		return from, expiry
	}
	from = week.Add(expiry.Add(-weekBurn).Sub(week) / weekLength * weekLength)
	to = from.Add(weekLength)
	if expiry.Before(to) {
		to = expiry
	}
	return from, to
}

// lastRefill is when weekly use last fell in the running week, from an
// account's history. Claude keeps the week's dates through a refill, so the
// pace of use has to be measured from the refill.
func lastRefill(h []sample, week window, now time.Time) time.Time {
	w, running := effective(week, now)
	if !running || w.length == 0 {
		return time.Time{}
	}
	start := w.resetAt.Add(-w.length)
	for i := len(h) - 1; i > 0 && !h[i-1].at.Before(start); i-- {
		if h[i].week >= 0 && h[i].week <= h[i-1].week-refillDrop {
			return h[i].at
		}
	}
	return time.Time{}
}
