// Command mock stands in for three things in the smoke test.
//
// As the Claude API it answers POST /v1/messages after -delay, so the test
// can look at the plugin while a request runs.
//
// As the core's management API it answers GET /v8/management/credentials with
// the one account the test named with POST /account. The core doesn't list
// API-key accounts there, and its OAuth accounts can't point at a local
// upstream, so this is how the plugin gets an account the core really routes to.
//
// As the provider behind POST /v8/management/requests/api-call it says that no
// window is running until the plugin's message starts one. Like Claude, it
// starts none for a message as small as "hi", but its headers name a reset time
// anyway.
//
// It logs what the plugin asks for as "check" and "message". A management_url
// with a path, such as /second, gets the same answers, and the log shows the
// path. That is how the test tells two versions of the plugin apart.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:18618", "address to listen on")
	key := flag.String("key", "", "management key the plugin must send")
	delay := flag.Duration("delay", 0, "how long a request to the Claude API takes")
	flag.Parse()

	var mu sync.Mutex
	var id string
	var end time.Time // of the account's 5-hour window

	http.HandleFunc("/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		time.Sleep(*delay)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"msg_mock","type":"message","role":"assistant","model":"claude-mock","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":3}}`)
	})
	// Names the account, and ends its window.
	http.HandleFunc("/account", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		id, end = string(raw), time.Time{}
		mu.Unlock()
	})
	http.HandleFunc("/v8/management/credentials", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		files := []any{}
		if id != "" {
			files = append(files, map[string]any{"id": id, "auth_index": "one", "provider": "claude", "label": "smoke"})
		}
		json.NewEncoder(w).Encode(map[string]any{"files": files})
	})
	http.HandleFunc("/v8/management/requests/api-call", func(w http.ResponseWriter, r *http.Request) {
		var call struct{ Method, URL, Data string }
		json.NewDecoder(r.Body).Decode(&call)
		mu.Lock()
		defer mu.Unlock()
		reply := map[string]any{"status_code": 200, "header": http.Header{}}
		if call.Method == http.MethodPost {
			log.Print("message")
			reset := time.Now().Add(5 * time.Hour)
			if len(call.Data) > 6000 {
				end = reset
			}
			reply["header"] = http.Header{
				"Anthropic-Ratelimit-Unified-5h-Utilization": {"0.0"},
				"Anthropic-Ratelimit-Unified-5h-Reset":       {fmt.Sprint(reset.Unix())},
			}
			reply["body"] = "{}"
		} else {
			log.Print("check")
			at := "null"
			if end.After(time.Now()) {
				at = end.UTC().Format(`"` + time.RFC3339 + `"`)
			}
			reply["body"] = `{"five_hour":{"utilization":0,"resets_at":` + at + `},"seven_day":null}`
		}
		json.NewEncoder(w).Encode(reply)
	})
	log.Fatal(http.ListenAndServe(*listen, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if i := strings.Index(r.URL.Path, "/v8/management/"); i >= 0 {
			if r.Header.Get("Authorization") != "Bearer "+*key {
				http.Error(w, "invalid key", http.StatusUnauthorized)
				return
			}
			log.Printf("%s %s", r.Method, r.URL.Path)
			r.URL.Path = r.URL.Path[i:]
		}
		http.DefaultServeMux.ServeHTTP(w, r)
	})))
}
