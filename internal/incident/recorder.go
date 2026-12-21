// Package incident records allowlisted diagnostics for Claude account restrictions.
package incident

import (
	"context"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"filippo.io/age"
	"github.com/MoeForge/moego/ojson"
	"github.com/google/uuid"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/logging"
	log "github.com/sirupsen/logrus"
)

const retention = 24 * time.Hour

type Recorder struct {
	dir       string
	recipient *age.X25519Recipient
	mu        sync.Mutex
	history   map[string][]*entry
}

type entry struct {
	At          time.Time `json:"at"`
	Request     string    `json:"request,omitempty"`
	Todo        string    `json:"todo_id,omitempty"`
	Message     string    `json:"message_id,omitempty"`
	Block       string    `json:"block_id,omitempty"`
	Status      int       `json:"status,omitempty"`
	CountTokens bool      `json:"count_tokens,omitempty"`
	Body        summary   `json:"body"`
}

type report struct {
	Account  string  `json:"account"`
	Reason   string  `json:"reason"`
	Requests []entry `json:"requests"`
}

// Attempt pins a dispatch-order window, so a delayed 403 never captures newer calls.
type Attempt struct {
	r       *Recorder
	account string
	window  []*entry
}

// OriginHeader names the todo/message/block behind a background call. Unlike the
// session header it does not take part in credential selection.
const OriginHeader = "X-Todoforai-Origin"

// origin returns the todo, message and block IDs of a request. Only canonical UUIDs
// are kept, so a client cannot place free text in a report.
func origin(headers http.Header) (ids [3]string) {
	if parts := strings.Split(headers.Get(OriginHeader), "/"); len(parts) == len(ids) {
		for i, part := range parts {
			ids[i] = canonicalUUID(part)
		}
	}
	if ids[0] == "" {
		ids[0] = canonicalUUID(headers.Get("X-Claude-Code-Session-Id"))
	}
	return ids
}

func canonicalUUID(s string) string {
	if id, err := uuid.Parse(s); err == nil && len(s) == 36 {
		return id.String()
	}
	return ""
}

func (r *Recorder) Begin(ctx context.Context, account string, headers http.Header, body []byte, countTokens bool) *Attempt {
	if r == nil || r.recipient == nil || account == "" {
		return nil
	}
	ids := origin(headers)
	e := &entry{Todo: ids[0], Message: ids[1], Block: ids[2], CountTokens: countTokens, Body: summarize(body)}
	if id := logging.ShortRequestID(logging.GetRequestID(ctx)); len(id) == 8 {
		if _, err := hex.DecodeString(id); err == nil {
			e.Request = strings.Clone(id)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	e.At = time.Now().UTC()
	prev := r.history[account]
	if len(prev) == 10 {
		prev = prev[1:]
	}
	// Immutable slices: no reuse of storage behind earlier in-flight attempts.
	window := make([]*entry, len(prev)+1)
	copy(window, prev)
	window[len(prev)] = e
	r.history[account] = window
	return &Attempt{r: r, account: account, window: window}
}

// Response records the HTTP status even when decoding the error body fails.
func (a *Attempt) Response(status int) {
	if a == nil {
		return
	}
	a.r.mu.Lock()
	a.window[len(a.window)-1].Status = status
	a.r.mu.Unlock()
}

// ErrorBody inspects decoded upstream errors without retaining their text.
func (a *Attempt) ErrorBody(status int, body []byte) {
	if a == nil || status != http.StatusForbidden {
		return
	}
	reason := restriction(body)
	if reason == "" {
		return
	}
	a.r.mu.Lock()
	var entries []entry
	cutoff := time.Now().Add(-retention)
	for _, e := range a.window {
		if e.At.After(cutoff) {
			entries = append(entries, *e)
		}
	}
	a.r.mu.Unlock()
	if len(entries) > 0 {
		if err := a.r.save(report{a.account, reason, entries}); err != nil {
			log.Warn("Claude incident: encrypted save failed")
		}
	}
}

func restriction(body []byte) string {
	if len(body) > 64<<10 || !ojson.ValidBytes(body) {
		return ""
	}
	root := ojson.NewDoc(body)
	for _, path := range []string{"error.details.error_code", "error.code", "error.type", "error", "error_code", "code", "error_description", "error.message", "message"} {
		s := root.Get(path)
		if s.Type != ojson.String {
			continue
		}
		switch strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s.String())), ".") {
		case "oauth_not_allowed_for_organization", "oauth authentication is currently not allowed for this organization":
			return "oauth_not_allowed_for_organization"
		case "account_on_hold", "your account is on hold":
			return "account_on_hold"
		case "account_suspended", "account_disabled", "organization_disabled", "organization_suspended", "your account has been suspended", "this organization has been disabled", "your organization has been disabled":
			return "suspended_or_disabled"
		}
	}
	return ""
}

// Only fixed categories and counts cross the retention boundary. Never store
// strings backed by a body, including arbitrary model aliases or tool names.
type summary struct {
	Bytes     int            `json:"bytes"`
	Model     string         `json:"model"`
	Stream    bool           `json:"stream"`
	MaxTokens int64          `json:"max_tokens,omitempty"`
	Tools     int64          `json:"tools"`
	Messages  int            `json:"messages"`
	Blocks    map[string]int `json:"blocks,omitempty"`
}

func summarize(body []byte) summary {
	s := summary{Bytes: len(body), Model: "other"}
	if len(body) > 8<<20 || !ojson.ValidBytes(body) {
		return s
	}
	root := ojson.NewDoc(body)
	model := root.Get("model").String()
	for _, family := range []string{"claude-haiku", "claude-sonnet", "claude-opus", "claude-fable"} {
		if model == family || strings.HasPrefix(model, family+"-") {
			s.Model = family
			break
		}
	}
	s.Stream = root.Get("stream").Type == ojson.True
	if n := root.Get("max_tokens"); n.Type == ojson.Number && n.Int() > 0 && n.Int() <= 1<<20 {
		s.MaxTokens = n.Int()
	}
	s.Tools = root.Get("tools.#").Int()
	s.Blocks = make(map[string]int)
	root.Get("messages").ForEach(func(_, msg ojson.Result) bool {
		s.Messages++
		content := msg.Get("content")
		if content.Type == ojson.String {
			s.Blocks["text"]++
		} else if content.IsArray() {
			content.ForEach(func(_, part ojson.Result) bool {
				switch part.Get("type").String() {
				case "text":
					s.Blocks["text"]++
				case "image":
					s.Blocks["image"]++
				case "document":
					s.Blocks["document"]++
				case "tool_use":
					s.Blocks["tool_use"]++
				case "tool_result":
					s.Blocks["tool_result"]++
				case "thinking":
					s.Blocks["thinking"]++
				default:
					s.Blocks["other"]++
				}
				return true
			})
		}
		return true
	})
	return s
}
