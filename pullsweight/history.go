package main

import (
	"strings"
	"sync"
	"time"
)

// looking guards every db's history, and lets one lookBack read at a time. It
// isn't reading, so the page about now never waits for a report about the past.
var looking sync.Mutex

// historyAge is how long a history is good for. Memory has the 30 days before
// now, so together they leave no gap.
const historyAge = 24 * time.Hour

// history is what a report needs from before the last 30 days, added up over
// the whole database. That takes 20 ms for 8 people after 75 days and seconds
// for a hundred times the rows. So the plugin does it once a day, when somebody
// opens the page, and never while anything waits but that page.
type history struct {
	at      time.Time
	tools   times            // when a tool was last called, by plainName
	groups  times            // when a plugin or server was, by plainName of its ID
	offered times            // when an agent first sent a tool's definition, by the tool's name
	reports map[string]int64 // the first hour that a person's computer reported on
	apart   map[string]bool  // MCP names without their mcp__ that some agent sent beside the one with it
}

// times are Unix times by name and person.
type times map[string]map[string]int64

// keep puts a time in m if better picks it over the one that is there.
func (m times) keep(name, person string, t int64, better func(a, b int64) int64) {
	if m[name] == nil {
		m[name] = map[string]int64{}
	}
	if old, ok := m[name][person]; ok {
		t = better(t, old)
	}
	m[name][person] = t
}

// of is the time that better picks for a name, for one person or for everyone.
// 0 means there is none.
func (m times) of(name, person string, better func(a, b int64) int64) (t int64) {
	if person != "" {
		return m[name][person]
	}
	for _, x := range m[name] {
		if t == 0 {
			t = x
		}
		t = better(t, x)
	}
	return t
}

func earlier(a, b int64) int64 { return min(a, b) }
func later(a, b int64) int64   { return max(a, b) }

// plainName is the name of a tool or group as both kinds of agents write it.
// Codex writes the - in an MCP name as _ in its code snippets.
func plainName(name string) string { return strings.ReplaceAll(name, "-", "_") }

// readHistory adds up the database at path.
func readHistory(path string, now time.Time) (*history, error) {
	s, err := sqliteOpenReader(path)
	if err != nil {
		return nil, err
	}
	defer s.close()
	h := &history{at: now, tools: times{}, groups: times{}, offered: times{}, reports: map[string]int64{}, apart: map[string]bool{}}
	// Memory has the rest, until the next history is read.
	old := now.Add(historyAge - memorySpan).Unix()
	for _, x := range []struct {
		q    string
		row  func(r sqliteRow)
		args []any
	}{
		{"SELECT person, tool, max(hour) FROM tool_calls WHERE hour < ? GROUP BY person, tool", func(r sqliteRow) {
			h.tools.keep(plainName(r.text(1)), r.text(0), r.int(2), later)
		}, []any{old}},
		{"SELECT person, kind || ':' || name, max(hour) FROM plugin_usage WHERE hour < ? GROUP BY person, kind, name", func(r sqliteRow) {
			h.groups.keep(plainName(r.text(1)), r.text(0), r.int(2), later)
		}, []any{old}},
		{"SELECT c.person, t.tool, min(c.first) FROM (SELECT person, toolset, min(first) AS first FROM chats WHERE last < ? GROUP BY person, toolset) c JOIN toolsets t ON t.id = c.toolset GROUP BY c.person, t.tool", func(r sqliteRow) {
			h.offered.keep(r.text(1), r.text(0), r.int(2), earlier)
		}, []any{old}},
		{"SELECT person, min(hour) FROM (SELECT person, hour FROM rtk_commands UNION ALL SELECT person, hour FROM rtk_savings UNION ALL SELECT person, hour FROM ctx_savings) GROUP BY person", func(r sqliteRow) {
			h.reports[r.text(0)] = r.int(1)
		}, nil},
		{"SELECT DISTINCT a.tool FROM toolsets a WHERE a.tool LIKE '%!_!_%' ESCAPE '!' AND a.tool NOT LIKE 'mcp!_!_%' ESCAPE '!' AND EXISTS (SELECT 1 FROM toolsets b WHERE b.id = a.id AND b.tool = 'mcp__' || a.tool)", func(r sqliteRow) {
			h.apart[r.text(0)] = true
		}, nil},
	} {
		if err := s.query(x.q, x.row, x.args...); err != nil {
			return nil, err
		}
	}
	return h, nil
}

// lookBack reads what a report needs beyond its window: the history, and for a
// month at now the month before. A report about now works without either, so a
// database that can't be read is no error here.
func (a *asked) lookBack() {
	d, before := a.onDisk()
	if d == nil {
		return
	}
	looking.Lock()
	defer looking.Unlock()
	if d.history == nil || a.now.Sub(d.history.at) > historyAge {
		if h, err := readHistory(d.path, a.now); err == nil {
			d.history = h
		}
	}
	if d.history != nil {
		a.history = d.history
	}
	if before != nil && before.readBefore(a.w.before()) == nil {
		a.before = before
	}
}

// onDisk is the plugin's db if it has a database. If memory has a window at now
// and not the one before it, before is the start of that one, as unsaved is.
func (a *asked) onDisk() (d, before *db) {
	st.Lock()
	defer st.Unlock()
	if d = st.db; d == nil || d.store == nil {
		return nil, nil
	}
	if a.w.live && a.w.start >= d.from && a.w.before().start < d.from {
		before = d.unsaved()
	}
	a.db = d
	return d, before
}

// readBefore adds the hours of a window to d, without its chats.
func (d *db) readBefore(w window) error {
	s, err := sqliteOpenReader(d.path)
	if err != nil {
		return err
	}
	defer s.close()
	d.from = w.start
	return readHours(s, d, w.start*3600, w.end*3600)
}
