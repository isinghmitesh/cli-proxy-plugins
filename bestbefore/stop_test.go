package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeCore stands in for the core's management API and counts what the plugin
// asks it. check answers a provider check.
type fakeCore struct {
	*httptest.Server
	reads, checks atomic.Int32
}

func startFakeCore(t *testing.T, files string, check http.HandlerFunc) *fakeCore {
	t.Helper()
	c := &fakeCore{}
	c.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/other") {
		case "/v8/management/credentials":
			c.reads.Add(1)
			fmt.Fprintf(w, `{"files": [%s]}`, files)
		case "/v8/management/requests/api-call":
			c.checks.Add(1)
			check(w, r)
		default:
			fmt.Fprint(w, `{}`)
		}
	}))
	t.Cleanup(c.Close)
	return c
}

func (c *fakeCore) config() string {
	return "management_url: " + c.URL + "\nmanagement_key: k\n"
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !done(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("gave up waiting for %s", what)
		}
	}
}

// The three ways a core stops the plugin all end the polling and save what
// waits. After a failed swap the core registers the same version again.
func TestHistoryIsSavedOnStop(t *testing.T) {
	for name, stopPlugin := range map[string]func(*testing.T){
		"plugin.quiesce":  func(t *testing.T) { call(t, "plugin.quiesce", struct{}{}) },
		"plugin.shutdown": func(t *testing.T) { call(t, "plugin.shutdown", struct{}{}) },
		"C shutdown":      func(*testing.T) { cliproxyPluginShutdown() },
	} {
		t.Run(name, func(t *testing.T) {
			if !hasSQLite() {
				t.Skip("this system has no SQLite library")
			}
			// The provider never answers, so each stop comes during a check.
			core := startFakeCore(t, quotaFile("a", time.Now()), func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				<-r.Context().Done()
			})
			register(t, core.config())
			st.Lock()
			s, path := st.cfg, st.historyPath
			st.Unlock()
			// Poll far more often than the config allows, so a loop that goes on shows.
			s.refresh = 5 * time.Millisecond
			startPoller(s)
			waitFor(t, "polls and a provider check", func() bool { return core.reads.Load() > 5 && core.checks.Load() > 0 })
			start := time.Now()
			stopPlugin(t)
			if took := time.Since(start); took > time.Second {
				t.Errorf("the stop took %v, and the core waits for it", took)
			}
			reads, checks := core.reads.Load(), core.checks.Load()

			// Calls that come late still get an answer from the last read, and
			// start nothing.
			if id, handled := pick(t, "a", "b"); id != "a" || !handled {
				t.Errorf("a late pick: %q %v", id, handled)
			}
			if s := manage(t, "GET", "ranking", time.Now()); len(s.Providers) != 1 || s.Checking != 0 {
				t.Errorf("a late GET ranking: %+v", s)
			}
			if s := manage(t, "POST", "refresh", time.Now().Add(90*time.Second)); len(s.Providers) != 1 || s.Checking != 0 {
				t.Errorf("a late POST refresh: %+v", s)
			}
			stopPlugin(t)
			time.Sleep(50 * time.Millisecond)
			if r, c := core.reads.Load(), core.checks.Load(); r != reads || c != checks {
				t.Errorf("after the stop: %d polls and %d checks", r-reads, c-checks)
			}

			call(t, "plugin.reconfigure", map[string]any{"schema_version": 16, "config_yaml": fmt.Appendf(nil, "%shistory_file: %q\n", core.config(), path)})
			waitFor(t, "polls and checks after the core took this version back", func() bool { return core.reads.Load() > reads && core.checks.Load() > checks })
			// The loop saves right after its first poll, and next in 30 seconds.
			waitFor(t, "its first save", func() bool {
				st.Lock()
				defer st.Unlock()
				return !st.expiredDue.IsZero()
			})
			now := time.Now()
			st.Lock()
			recordHistory(historySnap(now, account{id: "a", provider: "claude", week: window{known: true, used: 42, resetAt: now.Add(time.Hour), length: weekLength}}))
			st.Unlock()
			pick(t, "a", "b")
			stopPlugin(t)
			if got := storedRows(t, path, "a", time.Unix(now.Unix(), 0)); !strings.HasSuffix(got, "[0 42 -1]") {
				t.Errorf("stored samples: %q", got)
			}
			if n := countDecisions(t, path); n != 1 {
				t.Errorf("%d decisions stored, want 1", n)
			}
		})
	}
}

// quotaFile is a credentials entry for a Claude account whose headers were
// seen at that time.
func quotaFile(id string, seen time.Time) string {
	return fmt.Sprintf(`{"id": %q, "provider": "claude", "auth_index": "i", "quota": {"observed_at": %q, "signals": {
		"anthropic-ratelimit-unified-5h-utilization": "0.1", "anthropic-ratelimit-unified-7d-utilization": "0.2"}}}`, id, seen.Format(time.RFC3339Nano))
}

func countDecisions(t *testing.T, path string) (n int64) {
	t.Helper()
	db, err := sqliteOpen(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.close()
	if err := db.query("SELECT COUNT(*) FROM decisions", func(r sqliteRow) { n = r.int(0) }); err != nil {
		t.Fatal(err)
	}
	return n
}

// manage sends a management request the way the core does.
func manage(t *testing.T, method, route string, now time.Time) (s status) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"Method": method, "Path": "/v0/management/bestbefore/" + route})
	raw, err := handleManagement(body, now)
	if err != nil {
		t.Fatal(err)
	}
	var e struct {
		Result struct {
			StatusCode int
			Body       []byte
		}
	}
	if err := json.Unmarshal(raw, &e); err != nil || e.Result.StatusCode != 200 {
		t.Fatalf("%s %s: %v %s", method, route, err, raw)
	}
	if err := json.Unmarshal(e.Result.Body, &s); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(e.Result.Body), `"checking":0`) {
		t.Errorf("%s %s: checking should be left out when it is 0", method, route)
	}
	return s
}

// A disk that never answers can't hold up the core. The history is saved and
// closed by a later stop, once the disk is back.
func TestHistoryStopGivesUpOnAStuckDisk(t *testing.T) {
	if !hasSQLite() {
		t.Skip("this system has no SQLite library")
	}
	defer func(d time.Duration) { stopWait = d }(stopWait)
	stopWait = 50 * time.Millisecond
	core := startFakeCore(t, "", nil)
	register(t, core.config())
	waitFor(t, "a poll", func() bool { return core.reads.Load() > 0 && everFetched() })
	st.Lock()
	path := st.historyPath
	st.Unlock()
	open := func() bool {
		st.Lock()
		defer st.Unlock()
		return st.historyDB != nil
	}

	historyFiles.Lock()
	pick(t, "a", "b")
	st.Lock()
	s := st.cfg
	st.Unlock()
	s.refresh = time.Hour
	startPoller(s) // its first save hangs
	for range 2 {
		start := time.Now()
		call(t, "plugin.quiesce", struct{}{})
		if took := time.Since(start); took > time.Second {
			t.Errorf("a stuck disk held up the stop for %v", took)
		}
		if !open() {
			t.Error("the history closed under a write that still runs")
		}
	}
	historyFiles.Unlock()
	stopWait = 10 * time.Second
	call(t, "plugin.shutdown", struct{}{})
	if n := countDecisions(t, path); n != 1 || open() {
		t.Errorf("once the disk answers: %d decisions stored, open %v", n, open())
	}
}

// Without SQLite the whole history is one JSON file. The core shuts replaced
// versions down long after the new version took the file over.
func TestHistoryFileBelongsToTheNewVersion(t *testing.T) {
	hasSQLite()
	defer func(v bool) { sqliteAvailable = v }(sqliteAvailable)
	sqliteAvailable = false
	register(t, testConfig)
	now := time.Now()
	st.Lock()
	recordHistory(historySnap(now, account{id: "a", provider: "claude", week: window{known: true, used: 42, resetAt: now.Add(time.Hour)}}))
	js := strings.TrimSuffix(st.historyPath, filepath.Ext(st.historyPath)) + ".json"
	st.Unlock()
	call(t, "plugin.quiesce", struct{}{})
	if raw, err := os.ReadFile(js); err != nil || !strings.Contains(string(raw), ",42,null]") {
		t.Errorf("saved on quiesce: %s %v", raw, err)
	}
	if err := os.WriteFile(js, []byte("the new version's"), 0o600); err != nil {
		t.Fatal(err)
	}
	cliproxyPluginShutdown()
	if raw, _ := os.ReadFile(js); string(raw) != "the new version's" {
		t.Errorf("the replaced version overwrote the file: %s", raw)
	}
}

// Neither a failed swap nor a changed setting is a reason to ask a provider
// again that said to wait.
func TestRestartKeepsRetryTimes(t *testing.T) {
	core := startFakeCore(t, `{"id": "a", "provider": "claude", "auth_index": "i"}`, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status_code": 429, "header": {"Retry-After": ["7200"]}, "body": "slow down"}`)
	})
	register(t, core.config())
	last := func() (usage usageState, fetched time.Time) {
		st.Lock()
		defer st.Unlock()
		if st.snap != nil {
			usage, fetched = st.snap.accounts["a"].usage, st.snap.fetchedAt
		}
		return usage, fetched
	}
	waitFor(t, "the first check", func() bool { usage, _ := last(); return usage.err != "" })
	before, fetched := last()
	if in := time.Until(before.next); in < 119*time.Minute || in > 2*time.Hour {
		t.Errorf("the next check is in %v, want the 2 hours the provider asked for", in)
	}
	st.Lock()
	history := fmt.Sprintf("history_file: %q\n", st.historyPath)
	st.Unlock()
	configure := func(yaml string) {
		_, fetched = last()
		call(t, "plugin.reconfigure", map[string]any{"schema_version": 16, "config_yaml": []byte(history + yaml)})
		waitFor(t, "a poll", func() bool { _, now := last(); return now.After(fetched) })
	}
	for what, yaml := range map[string]string{
		"a failed swap":  core.config(),
		"a new interval": core.config() + "usage_refresh_seconds: 60\n",
		"a new key":      "management_url: " + core.URL + "\nmanagement_key: other\n",
	} {
		call(t, "plugin.quiesce", struct{}{})
		configure(yaml)
		st.Lock()
		next, _ := nextUsage(time.Now())
		st.Unlock()
		if after, _ := last(); after != before || next.id != "" {
			t.Errorf("after %s the retry time is gone: %+v, next %q", what, after, next.id)
		}
	}

	// Another address can be another core, so its accounts start over.
	configure("management_url: " + core.URL + "/other\nmanagement_key: k\n")
	waitFor(t, "a check through the other address", func() bool { return core.checks.Load() == 2 })
}
