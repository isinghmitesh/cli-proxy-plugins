package main

import (
	"time"
)

const historySchema = `
CREATE TABLE IF NOT EXISTS accounts(
	id TEXT PRIMARY KEY, label TEXT NOT NULL, provider TEXT NOT NULL,
	first_seen INTEGER NOT NULL, last_use INTEGER NOT NULL) WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS windows(
	account TEXT NOT NULL, start_at INTEGER NOT NULL, end_at INTEGER NOT NULL, started_by TEXT NOT NULL,
	sent_at INTEGER NOT NULL, first_use INTEGER NOT NULL,
	PRIMARY KEY(account, start_at)) WITHOUT ROWID;`

// history is the plugin's database. Only the loop uses it. Times are Unix
// seconds, and 0 is a time that isn't known. Nothing is deleted from it.
type history struct {
	path string
	db   *sqliteDB
	next time.Time // when to try to open it again
}

func openHistory(path string) *history {
	h := &history{path: path}
	h.open()
	return h
}

func (h *history) open() {
	var err error
	msg := "The core has no home folder, so history lasts only until it restarts. Set history_file to keep it."
	if h.path != "" {
		h.db, err = sqliteStore(h.path, historySchema, loadHistory)
		if msg = ""; err != nil {
			msg = err.Error()
			h.next = wallNow().Add(time.Minute)
		}
	}
	st.Lock()
	st.histErr = msg
	st.Unlock()
}

// loadHistory adds what the database has to what is in memory. Memory wins,
// because it is newer when the loop restarts.
func loadHistory(db *sqliteDB) error {
	st.Lock()
	defer st.Unlock()
	loaded := map[string]*tracked{}
	err := db.query("SELECT id, label, provider, first_seen, last_use FROM accounts", func(r sqliteRow) {
		id := r.text(0)
		first, use := fromUnix(r.int(3)), fromUnix(r.int(4))
		if t := st.accounts[id]; t != nil {
			t.firstSeen, t.lastUse = first, latest(t.lastUse, use)
			return
		}
		t := &tracked{account: account{id: id, label: r.text(1), provider: r.text(2)}, firstSeen: first, lastUse: use}
		st.accounts[id], loaded[id] = t, t
	})
	if err != nil {
		return err
	}
	return db.query("SELECT account, start_at, end_at, started_by, sent_at, first_use FROM windows WHERE end_at > ? ORDER BY account, start_at", func(r sqliteRow) {
		if t := loaded[r.text(0)]; t != nil {
			t.windows = append(t.windows, span{start: fromUnix(r.int(1)), end: fromUnix(r.int(2)), by: r.text(3), sentAt: fromUnix(r.int(4)), firstUse: fromUnix(r.int(5))})
		}
	}, wallNow().Add(-keepWindows).Unix())
}

// save writes what changed since the last save.
func (h *history) save() {
	if h.db == nil {
		if h.path == "" || wallNow().Before(h.next) {
			return
		}
		if h.open(); h.db == nil {
			return
		}
	}
	type accountRow struct {
		t    *tracked
		args []any
	}
	type windowRow struct {
		id string
		w  span
	}
	var accounts []accountRow
	var windows []windowRow
	st.Lock()
	for id, t := range st.accounts {
		if t.unsaved {
			accounts = append(accounts, accountRow{t, []any{id, t.label, t.provider, toUnix(t.firstSeen), toUnix(t.lastUse)}})
			t.unsaved = false
		}
		for i := range t.windows {
			if t.windows[i].unsaved {
				windows = append(windows, windowRow{id, t.windows[i]})
				t.windows[i].unsaved = false
			}
		}
	}
	st.Unlock()
	if len(accounts)+len(windows) == 0 {
		return
	}
	err := h.db.transaction(func() error {
		for _, a := range accounts {
			if err := h.exec("INSERT OR REPLACE INTO accounts(id, label, provider, first_seen, last_use) VALUES(?,?,?,?,?)", a.args...); err != nil {
				return err
			}
		}
		for _, r := range windows {
			w := r.w
			if err := h.exec("INSERT OR REPLACE INTO windows(account, start_at, end_at, started_by, sent_at, first_use) VALUES(?,?,?,?,?,?)",
				r.id, toUnix(w.start), toUnix(w.end), w.by, toUnix(w.sentAt), toUnix(w.firstUse)); err != nil {
				return err
			}
		}
		return nil
	})
	st.Lock()
	defer st.Unlock()
	if err == nil {
		st.histErr = ""
		return
	}
	// The next save tries them again.
	st.histErr = err.Error()
	for _, a := range accounts {
		a.t.unsaved = true
	}
	for _, r := range windows {
		ws := st.accounts[r.id].windows
		for i := range ws {
			if ws[i].start.Equal(r.w.start) {
				ws[i].unsaved = true
			}
		}
	}
}

func (h *history) exec(sql string, args ...any) error {
	s, err := h.db.prepare(sql)
	if err != nil {
		return err
	}
	defer s.close()
	return s.run(args...)
}

func (h *history) close() {
	h.save()
	h.db.close()
}

func toUnix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func fromUnix(s int64) time.Time {
	if s == 0 {
		return time.Time{}
	}
	return time.Unix(s, 0)
}
