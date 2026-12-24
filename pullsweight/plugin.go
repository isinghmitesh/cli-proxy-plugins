package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// pluginVersion is set at release time with -ldflags "-X main.pluginVersion=...".
var pluginVersion = "0.0.0-dev"

const (
	pluginID = "pullsweight"
	// Schema 13 lets the plugin skip request bodies on responses, and schema
	// 7 skip the request body after credential selection. Every capability
	// above 13 that it could get is opt-in.
	minSchema = 13
	maxSchema = 16
	repoURL   = "https://github.com/isinghmitesh/cli-proxy-plugins"
	// queueSize and queueBytes bound the request bodies waiting to be read.
	// When the reader falls behind, new requests go uncounted rather than
	// held up.
	queueSize  = 64
	queueBytes = 64 << 20
	saveEvery  = time.Minute
)

// logoURL is logo.svg. The store entry in store.json points at the same file.
// EasyCLIProxyAPI only loads http and https logo URLs.
const logoURL = "https://raw.githubusercontent.com/isinghmitesh/cli-proxy-plugins/main/pullsweight/logo.svg"

var usagePageHTML = []byte(strings.NewReplacer("{{version}}", html.EscapeString(pluginVersion)).Replace(usagePage))

var st = struct {
	sync.Mutex
	configured bool
	cfg        settings
	db         *db
	scanned    int64
	failed     int64
	lastErr    string
	lastErrAt  time.Time
	saveErr    string
	saveErrAt  time.Time // when saving began to fail
	started    time.Time // when the core loaded the plugin, so when scanned began
}{}

// dropped counts requests skipped because the queue was full, and queued
// is the size of the bodies waiting. The request path updates both without
// taking st.
var dropped, queued atomic.Int64

func handleMethod(method string, body []byte) ([]byte, error) {
	switch method {
	case "plugin.register", "plugin.reconfigure":
		return configure(body)
	case "plugin.quiesce":
		if err := quiesce(); err != nil {
			return nil, err
		}
		return okEnvelope(struct{}{})
	case "plugin.shutdown":
		stopWorker()
		closeStore()
		return okEnvelope(struct{}{})
	case "request.intercept_before":
		return interceptBefore(body, time.Now())
	case "request.intercept_after":
		return okEnvelope(struct{}{})
	case "response.intercept_after":
		return interceptResponse(body, time.Now())
	case "management.register":
		return registerManagement()
	case "management.handle":
		return handleManagement(body, time.Now())
	default:
		return errorEnvelope("unknown_method", "unknown method: "+method), nil
	}
}

// ---------- registration and config ----------

type lifecycleRequest struct {
	ConfigYAML    []byte `json:"config_yaml"`
	SchemaVersion uint32 `json:"schema_version"`
}

func configure(body []byte) ([]byte, error) {
	var req lifecycleRequest
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			return nil, err
		}
	}
	if req.SchemaVersion < minSchema {
		return nil, fmt.Errorf("pullsweight needs plugin schema version %d or newer, and this core sent %d. Update CLIProxyAPI", minSchema, req.SchemaVersion)
	}
	cfg, err := parseConfig(req.ConfigYAML)
	if err != nil {
		return nil, err
	}
	st.Lock()
	old := st.db
	moving := old == nil || old.path != cfg.dataFile
	st.Unlock()
	if moving {
		now := time.Now()
		d, note, err := openDB(cfg.dataFile, now)
		if err != nil {
			return nil, err // the old database stays in use
		}
		st.Lock()
		st.db = d
		if note != "" {
			st.lastErr, st.lastErrAt = note, now
		}
		st.Unlock()
		old.saveAndClose(now)
	}
	st.Lock()
	st.cfg = cfg
	st.configured = true
	if st.started.IsZero() {
		st.started = time.Now()
	}
	st.Unlock()
	startWorker()
	return okEnvelope(registration(min(req.SchemaVersion, maxSchema)))
}

func registration(schema uint32) map[string]any {
	field := func(name, typ string, def any, desc string) map[string]any {
		return map[string]any{"Name": name, "Type": typ, "Default": def, "Description": desc}
	}
	return map[string]any{
		"schema_version": schema,
		"metadata": map[string]any{
			"Name":             "Pulls Weight",
			"Version":          pluginVersion,
			"Author":           "isinghmitesh",
			"Logo":             logoURL,
			"GitHubRepository": repoURL,
			"ConfigFields": []any{
				field("data_file", "string", defaultDataFile, "The SQLite database that keeps the plugin's counts for good. It holds tool names and shell program names, never prompts, commands or results."),
			},
		},
		"capabilities": map[string]any{
			"request_interceptor":                      true,
			"request_interceptor_omit_body_after":      true,
			"response_interceptor":                     true,
			"response_interceptor_omit_request_bodies": true,
			"management_api":                           true,
		},
	}
}

// quiesce stops the plugin before the core loads another version of it. That
// version reads its totals from the database and writes them back whole, so
// counts this one saved any later would be missed or overwrite the other's.
// If the new version doesn't load, the core registers this one again, and
// configure starts it. While another program has the database locked, this one
// stops nothing and returns an error, and the core keeps it for now. Any other
// error may never go away, and would keep every new version out.
func quiesce() error {
	flush(time.Now())
	st.Lock()
	saveErr, inMemory := st.saveErr, st.db != nil && st.db.store == nil
	st.Unlock()
	if strings.Contains(saveErr, "locked") {
		return fmt.Errorf("pullsweight couldn't save its counts: %s", saveErr)
	}
	stopWorker()
	// Without SQLite the counts are only here, so they stay for that register.
	if !inMemory {
		closeStore()
	}
	return nil
}

// ---------- reading requests ----------

type interceptRequest struct {
	Body        json.RawMessage // a JSON string holding the body in base64
	Headers     http.Header
	CallerScope string
	Metadata    map[string]any
}

type job struct {
	at      time.Time
	body    json.RawMessage
	headers http.Header
	person  string
}

// interceptBefore queues the request body for the worker and lets the
// request through at once. The plugin never changes or blocks a request.
func interceptBefore(body []byte, now time.Time) ([]byte, error) {
	pass := func() ([]byte, error) { return okEnvelope(struct{}{}) }
	var req interceptRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return pass()
	}
	path, _ := req.Metadata["request_path"].(string)
	if len(req.Body) < 3 || req.Body[0] != '"' || skippedPath(path) {
		return pass()
	}
	person := req.CallerScope
	if person == "" {
		person, _ = req.Metadata["caller_scope"].(string)
	}
	// stopWorker takes the lock too, so it reads every request queued here.
	worker.Lock()
	defer worker.Unlock()
	if worker.jobs == nil {
		return pass()
	}
	size := int64(len(req.Body))
	if queued.Add(size) > queueBytes {
		queued.Add(-size)
		dropped.Add(1)
		return pass()
	}
	select {
	case worker.jobs <- job{at: now, body: req.Body, headers: req.Headers, person: person}:
	default:
		queued.Add(-size)
		dropped.Add(1)
	}
	return pass()
}

// skippedPath says whether a request repeats a conversation without a new
// turn: token counts and Codex's compaction.
func skippedPath(path string) bool {
	for _, s := range []string{"/count_tokens", ":countTokens", "/input_tokens", "/compact"} {
		if strings.HasSuffix(path, s) {
			return true
		}
	}
	return false
}

var worker struct {
	sync.Mutex
	jobs chan job
	stop chan struct{}
	done chan struct{}
}

// running says whether the plugin counts. It doesn't between plugin.quiesce
// and the next register.
func running() bool {
	worker.Lock()
	defer worker.Unlock()
	return worker.jobs != nil
}

func startWorker() {
	worker.Lock()
	defer worker.Unlock()
	if worker.jobs != nil {
		return
	}
	worker.jobs = make(chan job, queueSize)
	worker.stop = make(chan struct{})
	worker.done = make(chan struct{})
	go work(worker.jobs, worker.stop, worker.done)
}

// stopWorker reads what is queued, saves and stops.
func stopWorker() {
	worker.Lock()
	stop, done := worker.stop, worker.done
	worker.jobs, worker.stop, worker.done = nil, nil, nil
	worker.Unlock()
	if stop == nil {
		return
	}
	close(stop)
	<-done
}

func work(jobs <-chan job, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	tick := time.NewTicker(saveEvery)
	defer tick.Stop()
	for {
		select {
		case j := <-jobs:
			guard(func() { process(j) })
			queued.Add(-int64(len(j.body)))
		case now := <-tick.C:
			guard(func() { flush(now) })
		case <-stop:
			for {
				select {
				case j := <-jobs:
					guard(func() { process(j) })
					queued.Add(-int64(len(j.body)))
				default:
					guard(func() { flush(time.Now()) })
					return
				}
			}
		}
	}
}

// guard runs one piece of the worker's job. The worker is the plugin's own
// goroutine, where safeHandle can't catch a panic, and a panic there would
// stop the whole core. So a bug becomes the page's last error instead.
func guard(f func()) {
	defer func() {
		if r := recover(); r != nil {
			st.Lock() // process and flush release st with defer, so it is free here
			st.failed++
			st.lastErr, st.lastErrAt = fmt.Sprintf("pullsweight panic: %v", r), time.Now()
			st.Unlock()
		}
	}()
	f()
}

// scan is scanRequest, replaceable in tests.
var scan = scanRequest

// process reads one queued request.
func process(j job) {
	var body []byte
	err := json.Unmarshal(j.body, &body)
	if err == nil && !bytes.HasPrefix(bytes.TrimSpace(body), []byte("{")) {
		return // not JSON, such as an image upload: no tool calls
	}
	var s scanned
	if err == nil {
		s, err = scan(body, j.headers)
	}
	st.Lock()
	defer st.Unlock()
	if err != nil {
		st.failed++
		st.lastErr, st.lastErrAt = err.Error(), j.at
		return
	}
	st.scanned++
	if st.db != nil {
		st.db.record(j.at, j.person, clientName(j.headers), s)
	}
}

// storeMu guards the SQLite connection, which flush uses without st.
var storeMu sync.Mutex

// flushing lets one flush run at a time, because a write can add rows from the
// database to memory.
var flushing sync.Mutex

// flush writes what changed to the database and prunes memory. It copies
// the changes under st and writes after letting go, so the request path and
// the page never wait on the disk.
func flush(now time.Time) {
	st.Lock()
	d := st.db
	st.Unlock()
	if d != nil {
		d.save(now)
	}
}

func (d *db) save(now time.Time) {
	flushing.Lock()
	defer flushing.Unlock()
	st.Lock()
	b := d.takeBatch(now)
	st.Unlock()
	if b == nil {
		return
	}
	storeMu.Lock()
	var err error
	if d.store != nil && d.store.p != nil {
		err = writeBatch(d.store, b)
	}
	storeMu.Unlock()
	st.Lock()
	defer st.Unlock()
	d.finish(b, err, now)
	switch {
	case err == nil:
		st.saveErr, st.saveErrAt = "", time.Time{}
	case st.saveErr == "":
		st.saveErrAt = now
		fallthrough
	default:
		st.saveErr = err.Error()
	}
}

// closeStore lets go of the database when the core unloads or replaces the
// plugin.
func closeStore() {
	st.Lock()
	d := st.db
	st.db = nil
	st.Unlock()
	d.saveAndClose(time.Now())
}

// saveAndClose writes what the database is owed, once nothing records to it.
func (d *db) saveAndClose(now time.Time) {
	if d == nil {
		return
	}
	d.save(now)
	storeMu.Lock()
	defer storeMu.Unlock()
	d.store.close()
}

// ---------- local reports ----------

// reportHeader carries a report from local-report.sh on a teammate's
// computer, on a model list request made with the teammate's own key. The
// core checks the key, a model list costs nothing and counts toward no limit,
// and without this plugin the request is a plain model list. "probe" asks
// whether the plugin is here. The plugin answers in the same header: "ok"
// and its version, or "error" and why.
const reportHeader = "X-Pulls-Weight-Report"

var modelListPrefix = []byte(`{"Kind":"model_list"`)

// interceptResponse reads local reports. It looks only at model list
// responses whose request has reportHeader, and leaves every other response
// as it is.
func interceptResponse(body []byte, now time.Time) ([]byte, error) {
	pass := func() ([]byte, error) { return okEnvelope(struct{}{}) }
	if !bytes.HasPrefix(body, modelListPrefix) {
		return pass()
	}
	var req struct {
		RequestHeaders http.Header
		Metadata       map[string]any
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return pass()
	}
	value := headerValue(req.RequestHeaders, reportHeader)
	// Without an answer the reporter sends the same report on its next run.
	if value == "" || !running() {
		return pass()
	}
	answer := "ok " + pluginVersion
	if value != "probe" {
		person, _ := req.Metadata["caller_scope"].(string)
		if err := ingestReport(value, person, now); err != nil {
			answer = "error " + clip(err.Error(), 200)
			st.Lock()
			st.failed++
			st.lastErr, st.lastErrAt = "local report: "+err.Error(), now
			st.Unlock()
		}
	}
	h := http.Header{}
	h.Set(reportHeader, answer)
	return okEnvelope(map[string]any{"Headers": h})
}

func ingestReport(value, person string, now time.Time) error {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(value, "="))
	if err != nil {
		return fmt.Errorf("not base64url: %w", err)
	}
	var r localReport
	if err := json.Unmarshal(raw, &r); err != nil {
		return fmt.Errorf("not JSON: %w", err)
	}
	st.Lock()
	defer st.Unlock()
	if st.db == nil {
		return fmt.Errorf("the plugin is stopping")
	}
	return st.db.recordReport(now, person, r)
}

// ---------- management API ----------

func registerManagement() ([]byte, error) {
	return okEnvelope(map[string]any{
		"routes": []map[string]string{
			{"Method": "GET", "Path": "pullsweight/report", "Description": "Tool, MCP server, plugin, skill and shell command usage for any time of up to 32 days."},
		},
		"resources": []map[string]string{
			{"Path": "usage", "Menu": "Pulls Weight", "Description": "Tool usage page. Signs in with the management key."},
		},
	})
}

type mgmtRequest struct {
	Method string
	Path   string
	Query  url.Values
}

func handleManagement(body []byte, now time.Time) ([]byte, error) {
	var req mgmtRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, err
	}
	path := strings.TrimRight(req.Path, "/")
	switch {
	case strings.HasPrefix(path, "/v0/management/") && strings.HasSuffix(path, "/"+pluginID+"/report"):
		// The core checked the management key before calling the plugin.
		out, err := answerReport(req.Query, now)
		if err != nil {
			code := http.StatusServiceUnavailable
			if errors.As(err, new(badWindow)) {
				code = http.StatusBadRequest
			}
			return jsonResponse(code, map[string]string{"error": err.Error()})
		}
		return jsonResponse(http.StatusOK, out)
	case strings.HasSuffix(path, "/plugins/"+pluginID+"/usage"):
		// Resource routes need no key, so the page is static. Its script
		// fetches the report with the management key.
		h := http.Header{}
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
		h.Set("Cache-Control", "no-store")
		return okEnvelope(map[string]any{"StatusCode": http.StatusOK, "Headers": h, "Body": usagePageHTML})
	}
	return jsonResponse(http.StatusNotFound, map[string]string{"error": "not found"})
}

func jsonResponse(code int, v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	return okEnvelope(map[string]any{"StatusCode": code, "Headers": h, "Body": raw})
}
