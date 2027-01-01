// Command mock stands in for two things in the smoke test.
//
// As the Claude API it answers POST /v1/messages with "served by <api key>",
// so the test can tell which account served a request.
//
// As the core's management API it answers GET /v8/management/credentials with
// the accounts and quota the test set with POST /accounts. The core doesn't
// list API-key accounts there, and its OAuth accounts can't point at a local
// upstream, so this is how the test gives the plugin quota for accounts the
// core really routes to.
//
// It logs each management request. A management_url with a path, such as
// /second, gets the same answers, and the log shows the path. That is how the
// test tells two versions of the plugin in one core apart.
//
//	go run ./scripts/mock -listen 127.0.0.1:18418 -key <management key>
//
// POST /accounts takes a JSON list of
// {"id", "used_5h", "reset_5h", "used_7d", "reset_7d"}: used as a fraction,
// reset in seconds from now.
//
// With -registry, GET /registry.json serves that file, so the core can check
// the repository's plugin store registry.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type acct struct {
	ID        string  `json:"id"`
	Provider  string  `json:"provider"`
	UsageOnly bool    `json:"usage_only"`
	Used5h    float64 `json:"used_5h"`
	Reset5h   float64 `json:"reset_5h"`
	Used7d    float64 `json:"used_7d"`
	Reset7d   float64 `json:"reset_7d"`
}

var (
	mu       sync.Mutex
	accounts []acct
	setAt    time.Time
)

func main() {
	listen := flag.String("listen", "127.0.0.1:18418", "address to listen on")
	key := flag.String("key", "", "management key the plugin must send")
	registry := flag.String("registry", "", "registry.json to serve at /registry.json")
	flag.Parse()

	if *registry != "" {
		http.HandleFunc("/registry.json", func(w http.ResponseWriter, r *http.Request) {
			log.Printf("GET /registry.json serves %s", *registry)
			http.ServeFile(w, r, *registry)
		})
	}

	http.HandleFunc("/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		k := r.Header.Get("X-Api-Key")
		if k == "" {
			k = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"msg_mock","type":"message","role":"assistant","model":"claude-mock","content":[{"type":"text","text":"served by %s"}],"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":3}}`, k)
	})

	http.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
		var list []acct
		if err := json.NewDecoder(r.Body).Decode(&list); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		accounts, setAt = list, time.Now()
		mu.Unlock()
		fmt.Fprintln(w, "ok")
	})

	http.HandleFunc("/v8/management/config", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+*key {
			http.Error(w, `{"error":"invalid management key"}`, http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"routing":{"strategy":"round-robin","session-affinity":true}}`)
	})

	http.HandleFunc("/v8/management/requests/api-call", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+*key {
			http.Error(w, "invalid key", http.StatusUnauthorized)
			return
		}
		var req struct {
			Index string `json:"auth_index"`
			URL   string
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for _, a := range accounts {
			if a.ID != req.Index {
				continue
			}
			reset := func(sec float64) time.Time { return setAt.Add(time.Duration(sec * float64(time.Second))) }
			var body any
			switch req.URL {
			case "https://api.anthropic.com/api/oauth/usage?cedar_ember=1&skip_spend=1":
				body = map[string]any{"five_hour": map[string]any{"utilization": a.Used5h * 100, "resets_at": reset(a.Reset5h)}, "seven_day": map[string]any{"utilization": a.Used7d * 100, "resets_at": reset(a.Reset7d)}}
			default:
				w.WriteHeader(400)
				return
			}
			raw, _ := json.Marshal(body)
			json.NewEncoder(w).Encode(map[string]any{"status_code": 200, "header": http.Header{"Content-Type": {"application/json"}}, "body": string(raw)})
			return
		}
		w.WriteHeader(404)
	})

	http.HandleFunc("/v8/management/credentials", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+*key {
			http.Error(w, `{"error":"invalid management key"}`, http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		unix := func(secs float64) string {
			return strconv.FormatInt(setAt.Add(time.Duration(secs*float64(time.Second))).Unix(), 10)
		}
		files := []map[string]any{}
		for _, a := range accounts {
			if a.Provider == "" {
				a.Provider = "claude"
			}
			if a.UsageOnly || a.Provider == "codex" {
				files = append(files, map[string]any{"id": a.ID, "provider": a.Provider, "auth_index": a.ID})
				continue
			}
			files = append(files, map[string]any{
				"id":         a.ID,
				"auth_index": a.ID,
				"provider":   a.Provider,
				"label":      a.ID,
				"quota": map[string]any{
					"observed_at": setAt.Format(time.RFC3339Nano),
					"signals": map[string]string{
						"Anthropic-Ratelimit-Unified-5h-Utilization": strconv.FormatFloat(a.Used5h, 'f', -1, 64),
						"Anthropic-Ratelimit-Unified-5h-Reset":       unix(a.Reset5h),
						"Anthropic-Ratelimit-Unified-7d-Utilization": strconv.FormatFloat(a.Used7d, 'f', -1, 64),
						"Anthropic-Ratelimit-Unified-7d-Reset":       unix(a.Reset7d),
					},
				},
			})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"files": files})
	})
	log.Fatal(http.ListenAndServe(*listen, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if i := strings.Index(r.URL.Path, "/v8/management/"); i >= 0 {
			log.Printf("%s %s", r.Method, r.URL.Path)
			r.URL.Path = r.URL.Path[i:]
		}
		http.DefaultServeMux.ServeHTTP(w, r)
	})))
}
