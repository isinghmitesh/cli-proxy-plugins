package main

import (
	"maps"
	"slices"
	"sort"
	"strings"
)

// One MCP tool can have two names. Claude Code calls it mcp__<server>__<tool>,
// and Codex does too or leaves out the mcp__, depending on its version and
// settings. The database keeps the names as the agents write them, and a report
// puts both in one row.
//
// Other agents' names stay apart, because they don't say for certain where the
// server ends: Gemini CLI writes mcp_<server>_<tool> and OpenCode
// <server>_<tool>. Codex also writes a - as _, and a server can have a tool of
// either name.

// otherName is an MCP tool's name with mcp__ if it has none, and without it
// otherwise. It is empty if that name isn't in the same group.
func otherName(tool string) string {
	other, long := strings.CutPrefix(tool, "mcp__")
	if !long {
		other = "mcp__" + tool
	}
	g, name := groupOf(tool)
	if g == groupBuiltin {
		return ""
	}
	if g2, name2 := groupOf(other); g2 != g || name2 != name {
		return ""
	}
	return other
}

// shortName is what both names of a tool have in common.
func shortName(tool string) string { return strings.TrimPrefix(tool, "mcp__") }

// sideBySide has the names without mcp__ that an agent sent beside the one with
// it. A set never changes, so each is looked at once. The caller holds st if d
// is the plugin's own.
func (d *db) sideBySide() map[string]bool {
	for h, set := range d.toolsets {
		if d.checked[h] {
			continue
		}
		d.checked[h] = true
		long := map[string]bool{}
		for _, t := range set {
			if strings.HasPrefix(t.Name, "mcp__") {
				long[t.Name] = true
			}
		}
		for _, t := range set {
			if long["mcp__"+t.Name] {
				d.apart[t.Name] = true
			}
		}
	}
	return d.apart
}

// sameTool returns a function that gives the other name of a tool, or an empty
// one if it has none. An agent that sends both names in one request has two
// tools, so those are apart. apart has the ones that the history knows of.
func (d *db) sameTool(apart map[string]bool) func(tool string) string {
	here := d.sideBySide()
	return func(tool string) string {
		if short := shortName(tool); here[short] || apart[short] {
			return ""
		}
		return otherName(tool)
	}
}

// pair is a tool whose two names both have a row.
type pair struct {
	group       *groupRow
	long, short *toolRow
}

// pairs lists the tools that have a row for each of their names.
func (s *sheet) pairs() (out []pair) {
	for _, g := range s.groups {
		for key, t := range g.rows {
			if long := g.rows[s.same(key)]; t.Kind == "tool" && long != nil && long.Key != shortName(long.Key) {
				out = append(out, pair{g, long, t})
			}
		}
	}
	return out
}

// joinNames makes one row of the two that a tool with two names has. Every
// group and total is added up by then, and stays as it is.
func joinNames(rows *sheet) {
	for _, p := range rows.pairs() {
		delete(p.group.rows, p.short.Key)
		p.group.rows[p.long.Key] = p.join(rows.both[p.short.Key])
	}
}

// join adds up the two rows. both has the chats that called either name, if
// each has calls. The numbers of each name stay in Names.
func (p pair) join(both *maxCount) *toolRow {
	a, b := p.long, p.short
	t := &toolRow{Key: a.Key, Name: a.Name, Kind: a.Kind, Calls: a.Calls + b.Calls, Errors: a.Errors + b.Errors, Denied: a.Denied + b.Denied, Bytes: a.Bytes + b.Bytes,
		// An agent sends one of the two, so no request carries both sizes.
		Defs: max(a.Defs, b.Defs), Names: []*toolRow{a, b}}
	if both != nil {
		t.Chats, t.ChatsMax = both.n, both.max
	} else { // one of them has none
		t.Chats, t.ChatsMax = a.Chats+b.Chats, a.ChatsMax+b.ChatsMax
	}
	// A chat has one set of tools, and no set has both names.
	t.Offered = a.Offered + b.Offered
	t.OfferedMax = max(a.Offered, a.OfferedMax) + max(b.Offered, b.OfferedMax)
	dropSame(&t.OfferedMax, t.Offered)
	t.Recent = a.Recent.with(b.Recent)
	sort.Slice(t.Names, func(i, j int) bool {
		x, y := t.Names[i], t.Names[j]
		return lessRow(x.Calls, y.Calls, x.Defs, y.Defs, x.Key, y.Key)
	})
	return t
}

// with is what the last 30 days say about a tool with two names. It is unused
// only if nobody called either.
func (r *Recent) with(o *Recent) *Recent {
	if r == nil || o == nil {
		if r == nil {
			r = o
		}
		return r
	}
	out := &Recent{LastUsed: max(r.LastUsed, o.LastUsed), DefFirst: r.DefFirst + o.DefFirst, DefResent: r.DefResent + o.DefResent, Offered: r.Offered}
	if out.Offered == 0 || o.Offered != 0 && o.Offered < out.Offered {
		out.Offered = o.Offered
	}
	unused := func(x *Recent) bool { return x.Idle || x.Unseen }
	switch {
	case unused(r) && unused(o):
		out.Idle, out.Unseen, out.New = r.Idle && o.Idle, r.Unseen || o.Unseen, r.New && o.New
		if out.Idle {
			first, resent := *r.First+*o.First, *r.Resent+*o.Resent
			out.First, out.Resent = &first, &resent
		}
	case unused(r):
		out.LastUsed, out.UnusedIn, out.UnseenIn = o.LastUsed, r.UnusedIn, r.UnseenIn
	case unused(o):
		out.LastUsed, out.UnusedIn, out.UnseenIn = r.LastUsed, o.UnusedIn, o.UnseenIn
	}
	return out
}

// wasteful lists the agents that sent each of these definitions in the last 30
// days and didn't call the tool, while others called it by its other name. It
// also says who those others were.
func wasteful(d *db, a *asked, names map[string]bool, same func(string) string) (unused, users map[string]string) {
	sent, called := map[string]map[string]bool{}, map[string]map[string]bool{} // agents by name
	for name := range names {
		sent[name], called[plainName(same(name))] = map[string]bool{}, map[string]bool{}
	}
	sets := map[[2]string]bool{} // by agent
	for _, c := range d.chats {
		if c.Last < a.recent || a.person != "" && c.Person != a.person {
			continue
		}
		sets[[2]string{c.Client, c.Toolset}] = true
		for k, u := range c.Used {
			tool, _, _ := strings.Cut(k, "\x00")
			if by := called[plainName(tool)]; by != nil && u[1] >= a.recent {
				by[c.Client] = true
			}
		}
	}
	for by := range sets {
		for _, t := range d.toolsets[by[1]] {
			if sent[t.Name] != nil {
				sent[t.Name][by[0]] = true
			}
		}
	}
	unused, users = map[string]string{}, map[string]string{}
	for name, by := range sent {
		callers := called[plainName(same(name))]
		maps.DeleteFunc(by, func(client string, _ bool) bool { return callers[client] })
		unused[name], users[same(name)] = agentList(by), agentList(callers)
	}
	return unused, users
}

func agentList(by map[string]bool) string { return strings.Join(slices.Sorted(maps.Keys(by)), ", ") }
