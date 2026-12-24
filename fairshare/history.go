package main

import (
	"fmt"
	"maps"
	"os"
)

// This file reads more of the database than the last 7 days, which are in
// memory. With a million requests that takes a second or two, so it never
// happens under st, which every proxied request waits for.

// readFile runs f on a connection of its own. The ledger's connection must not
// be used without st, and a crash inside the SQLite library would take the
// proxy down. A read-only connection never writes, so it can't collide with the
// ledger's, and requests are recorded while it reads.
func readFile(path string, f func(*sqliteDB) error) error {
	db, err := sqliteOpen(path, false)
	if err != nil {
		return err
	}
	defer db.close()
	// In one transaction, so all queries see the same requests.
	if err := db.exec("BEGIN"); err != nil {
		return err
	}
	return f(db)
}

// learnNames finds out who sent requests and since when. It goes through the
// whole database, so it does that once and without st.
func learnNames() {
	st.Lock()
	l := st.led
	if l.db == nil || l.learned {
		st.Unlock()
		return
	}
	added := maps.Clone(l.added)
	st.Unlock()

	type request struct {
		name string
		at   int64
	}
	var firsts []request
	err := readFile(l.file, func(db *sqliteDB) error {
		row := func(r sqliteRow) {
			if r.int(1) > 0 {
				firsts = append(firsts, request{r.text(0), r.int(1)})
			}
		}
		err := db.query("SELECT person, min(at) FROM requests GROUP BY person", row)
		for _, f := range firsts {
			// Someone else had this name before. Look for the first one since.
			if at := added[f.name]; err == nil && f.at <= at {
				err = db.query("SELECT ?1, min(at) FROM requests WHERE person = ?1 AND at > ?2", row, f.name, at)
			}
		}
		return err
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "fairshare: look up the first requests: %v. The next change of the config tries again\n", err)
		return
	}
	st.Lock()
	defer st.Unlock()
	for _, f := range firsts {
		if f.at <= l.added[f.name] {
			f.name = earlier(f.name)
		}
		l.sent(f.name, f.at)
	}
	l.learned = true
}
