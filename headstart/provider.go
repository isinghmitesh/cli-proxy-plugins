package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	claudeUsageURL   = "https://api.anthropic.com/api/oauth/usage"
	claudeMessageURL = "https://api.anthropic.com/v1/messages"
	codexUsageURL    = "https://chatgpt.com/backend-api/wham/usage"
	codexMessageURL  = "https://chatgpt.com/backend-api/codex/responses"
	maxRetryAfter    = 24 * time.Hour
)

// claudeWords is the length of the message to Claude, about a token each. Claude
// starts no window for a message as small as "hi". In a test on 28 December 2026
// one was running after messages of 500 and 2,000 words.
const claudeWords = 8000

// The core gives a provider 60 seconds to answer.
var httpClient = &http.Client{Timeout: 70 * time.Second}

var errNoAnswer = errors.New("The core's management API didn't answer")

// refusal is an answer from the provider other than 200.
type refusal struct {
	status  int
	message string
	quota   reading   // from the answer's headers
	retryAt time.Time // when the provider said to come back, if it did
}

func (r *refusal) Error() string {
	if r.status == http.StatusUnauthorized || r.status == http.StatusForbidden {
		return fmt.Sprintf("The provider refused the account's sign-in (HTTP %d). Sign in to the account again", r.status)
	}
	s := fmt.Sprintf("The provider answered HTTP %d", r.status)
	if r.message != "" {
		s += ": " + r.message
	}
	return s
}

// listAccounts reads the core's accounts, with the quota headers on each one's
// last answer. This asks no provider.
func listAccounts(ctx context.Context, s settings) ([]account, error) {
	body, err := manage(ctx, s, http.MethodGet, "/v8/management/credentials", nil)
	if err != nil {
		return nil, err
	}
	return parseAuthFiles(body)
}

// readUsage asks an account's provider for its quota. This uses no quota.
func readUsage(ctx context.Context, s settings, a account) (reading, error) {
	url, h := claudeUsageURL, a.headers()
	if a.provider == "codex" {
		url = codexUsageURL
	}
	ans, err := send(ctx, s, a, http.MethodGet, url, h, "")
	if err != nil {
		return reading{}, err
	}
	return parseUsage(a.provider, []byte(ans.body), wallNow())
}

// sendMessage sends a message that is just big enough to start the account's
// 5-hour window, and returns the quota the answer's headers report.
func sendMessage(ctx context.Context, s settings, a account) (reading, error) {
	url, h := claudeMessageURL, a.headers()
	var msg map[string]any
	if a.provider == "claude" {
		h["anthropic-version"] = "2023-06-01"
		msg = map[string]any{
			"model":      s.claudeModel,
			"max_tokens": 1,
			"messages":   []any{map[string]any{"role": "user", "content": strings.Repeat("hi ", claudeWords)}},
		}
	} else {
		url = codexMessageURL
		h["Accept"] = "text/event-stream"
		h["session_id"] = newUUID()
		msg = map[string]any{
			"model":        s.codexModel,
			"instructions": ".",
			"input": []any{map[string]any{
				"type": "message", "role": "user",
				"content": []any{map[string]any{"type": "input_text", "text": "hi"}},
			}},
			"stream": true,
			"store":  false,
		}
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return reading{}, err
	}
	ans, err := send(ctx, s, a, http.MethodPost, url, h, string(data))
	if err != nil {
		return reading{}, err
	}
	if a.provider == "codex" {
		if err := codexCompleted(ans.body); err != nil {
			return reading{}, err
		}
	}
	return readHeaders(a.provider, ans.header, wallNow()), nil
}

// headers are what the account's provider expects. The core puts the token in.
func (a account) headers() map[string]string {
	h := map[string]string{"Authorization": "Bearer $TOKEN$", "Content-Type": "application/json"}
	if a.provider == "claude" {
		h["anthropic-beta"] = "oauth-2025-04-20"
		return h
	}
	h["originator"] = "codex_cli_rs"
	if a.accountID != "" {
		h["Chatgpt-Account-Id"] = a.accountID
	}
	return h
}

// codexCompleted checks the event stream, because Codex answers HTTP 200
// before it knows whether the request works.
func codexCompleted(stream string) error {
	for line := range strings.Lines(stream) {
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			continue
		}
		var e struct {
			Type     string `json:"type"`
			Response struct {
				Error struct {
					Message string `json:"message"`
				} `json:"error"`
			} `json:"response"`
		}
		if json.Unmarshal([]byte(data), &e) != nil {
			continue
		}
		switch e.Type {
		case "response.completed":
			return nil
		case "response.failed", "response.incomplete", "error":
			return errors.New(strings.TrimSpace("Codex didn't complete the message. " + shorten(e.Response.Error.Message)))
		}
	}
	return errors.New("Codex ended the message without completing it")
}

type answer struct {
	header map[string]string
	body   string
}

// send has the core send one request to a provider with the account's token.
func send(ctx context.Context, s settings, a account, method, url string, h map[string]string, data string) (answer, error) {
	call := map[string]any{"auth_index": a.authIndex, "method": method, "url": url, "header": h}
	if data != "" {
		call["data"] = data
	}
	payload, err := json.Marshal(call)
	if err != nil {
		return answer{}, err
	}
	raw, err := manage(ctx, s, http.MethodPost, "/v8/management/requests/api-call", payload)
	if err != nil {
		return answer{}, err
	}
	var reply struct {
		Status int         `json:"status_code"`
		Header http.Header `json:"header"`
		Body   string      `json:"body"`
	}
	if json.Unmarshal(raw, &reply) != nil || reply.Status == 0 {
		return answer{}, errors.New("The core's api-call answer wasn't readable")
	}
	ans := answer{header: map[string]string{}, body: reply.Body}
	for k, v := range reply.Header {
		if len(v) > 0 {
			ans.header[k] = v[0]
		}
	}
	if reply.Status != http.StatusOK {
		now := wallNow()
		return answer{}, &refusal{
			status:  reply.Status,
			message: errorMessage(reply.Body),
			quota:   readHeaders(a.provider, ans.header, now),
			retryAt: retryAfter(reply.Header.Get("Retry-After"), now),
		}
	}
	return ans, nil
}

// manage sends one request to the core's management API.
func manage(ctx context.Context, s settings, method, path string, payload []byte) ([]byte, error) {
	key, err := s.managementKey()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, s.url+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w at %s", errNoAnswer, s.url)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, fmt.Errorf("The management API refused the key (HTTP %d)", resp.StatusCode)
	case resp.StatusCode/100 != 2:
		return nil, fmt.Errorf("The management API answered HTTP %d: %s", resp.StatusCode, shorten(string(body)))
	}
	return body, nil
}

// errorMessage is the message in a provider's JSON error, if it has one.
func errorMessage(body string) string {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal([]byte(body), &e)
	return shorten(firstNonEmpty(e.Error.Message, e.Detail))
}

func shorten(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > 200 {
		return string(r[:200]) + "..."
	}
	return string(r)
}

// retryAfter reads a Retry-After header, which holds seconds or an HTTP date.
// The answer is at most a day away, and zero when the header says nothing.
func retryAfter(v string, now time.Time) time.Time {
	at, err := http.ParseTime(v)
	if sec, ok := number(strings.TrimSpace(v)); ok {
		at = now.Add(seconds(min(sec, maxRetryAfter.Seconds())))
	} else if err != nil {
		return time.Time{}
	}
	if limit := now.Add(maxRetryAfter); at.After(limit) {
		return limit
	}
	return at
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
