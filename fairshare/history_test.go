package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// record puts requests into the running plugin's ledger.
func record(t *testing.T, evs ...event) {
	t.Helper()
	st.Lock()
	defer st.Unlock()
	for _, e := range evs {
		if err := st.led.add(e, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
}

// The ledger writes while another connection reads the same file, as requests
// do during a history read. CI runs this with every system's own SQLite.
func TestLedgerReadWhileWriting(t *testing.T) {
	now := time.Now()
	l := openLedger(t, filepath.Join(t.TempDir(), "usage.db"), now)
	stored(t, l)
	const writes = 2000
	if err := l.db.query("SELECT sqlite_compileoption_used('THREADSAFE=0')", func(r sqliteRow) {
		if r.int(0) != 0 {
			t.Error("this SQLite library can't be used from two threads")
		}
	}); err != nil {
		t.Logf("this SQLite library doesn't say if two threads can use it: %v", err)
	}
	count := func() (n int64) {
		t.Helper()
		err := readFile(l.file, func(db *sqliteDB) error {
			var again int64
			if err := db.query("SELECT count(*) FROM requests", func(r sqliteRow) { n = r.int(0) }); err != nil {
				return err
			}
			time.Sleep(time.Millisecond)
			err := db.query("SELECT count(*), sum("+hourColumn+") FROM requests WHERE at > 0", func(r sqliteRow) { again = r.int(0) })
			if again != n {
				t.Errorf("one read counts %d requests, then %d", n, again)
			}
			if err := db.exec("DELETE FROM requests"); err == nil {
				t.Error("a history read can write")
			}
			return err
		})
		if err != nil {
			t.Fatalf("read while writing: %v", err)
		}
		return n
	}
	if n := count(); n != 0 {
		t.Errorf("%d requests at first", n)
	}
	written := make(chan error, 1)
	go func() {
		for i := range writes {
			if err := l.add(event{T: now.UnixMilli() + int64(i), User: "alice", Model: "m", Cost: 1, CW: 2, CW1h: 1}, now); err != nil {
				written <- err
				return
			}
		}
		written <- nil
	}()
	last, reads := int64(0), 0
	for last < writes {
		n := count()
		if n < last {
			t.Fatalf("%d requests, and %d before", n, last)
		}
		last = n
		reads++
		select {
		case err := <-written:
			if err != nil {
				t.Fatal(err)
			}
			if n := count(); n != writes {
				t.Fatalf("%d requests after %d writes", n, writes)
			}
			last = writes
		default:
		}
	}
	if raw, _ := os.ReadFile(l.lines); len(raw) != 0 {
		t.Errorf("writes failed during the reads: %.300s", raw)
	}
	t.Logf("%d reads during %d writes", reads, writes)
}

// since_ms is the first request ever, for the team and for each person, and
// former are the names that left. Both go through the whole database, once.
func TestSinceAndFormer(t *testing.T) {
	setup(t, "")
	got, fields := admin(t)
	if string(fields["since_ms"]) != "0" || string(fields["former"]) != "[]" || *got.Users[0].SinceMS != 0 {
		t.Errorf("without requests: since %s, former %s, alice %v", fields["since_ms"], fields["former"], *got.Users[0].SinceMS)
	}
	now := time.Now()
	ago := func(days int) int64 { return now.Add(-time.Duration(days) * window24h).UnixMilli() }
	record(t, event{T: ago(40), User: "hugo", Model: "m"}, event{T: ago(30), User: "alice", Model: "m"}, event{T: ago(50), User: "", Model: "m"}, event{T: ago(2), User: "alice", Model: "m"},
		event{T: ago(9), User: "Erin", Model: "m"})
	check := func(when string) {
		t.Helper()
		got, fields := admin(t)
		since := map[string]int64{}
		for _, u := range got.Users {
			since[u.Name] = *u.SinceMS
		}
		if *got.SinceMS != ago(50) || string(fields["former"]) != `["Erin","hugo"]` || since["alice"] != ago(30) || since["bob"] != 0 {
			t.Errorf("%s: since %d, former %s, people %v", when, *got.SinceMS, fields["former"], since)
		}
		me, raw := own(t, "alice")
		if *me.SinceMS != ago(30) || strings.Contains(raw, "former") || strings.Contains(raw, fmt.Sprint(ago(50))) {
			t.Errorf("%s: alice's own: %s", when, raw)
		}
	}
	check("at first")
	call(t, "plugin.shutdown", map[string]any{})
	people(t, "plugin.register", "alice", "bob")
	check("after a restart")
	// If the database can't be read, the times are left out, not wrong.
	st.led.learned = false
	if got, fields := admin(t); fields["since_ms"] != nil || got.Users[0].SinceMS != nil {
		t.Errorf("unknown: since %s", fields["since_ms"])
	}
	good := st.led.file
	st.led.file = filepath.Join(filepath.Dir(good), "gone.db")
	learnNames()
	st.led.file = good
	if st.led.learned {
		t.Error("learned the names from a file that isn't there")
	}
	people(t, "plugin.reconfigure", "alice", "bob")
	check("after the next change of the config")
}
