package incident

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/MoeForge/moego/json"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/logging"
)

const todoID = "0391c3d8-eef4-4abe-befe-7a5dd67d0ac6"

const denied = `{"error":{"type":"permission_error","details":{"error_code":"oauth_not_allowed_for_organization"},"message":"PRIVATE"}}`

func setup(t *testing.T) (*Recorder, *age.X25519Identity) {
	t.Helper()
	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLIPROXY_INCIDENT_DIR", filepath.Join(t.TempDir(), "incidents"))
	t.Setenv("CLIPROXY_INCIDENT_RECIPIENT", id.Recipient().String())
	r, err := StartFromEnv(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return r, id
}

func files(t *testing.T, r *Recorder, n int) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(r.dir, "*"))
	if err != nil || len(paths) != n {
		t.Fatalf("want %d files, got %v, err %v", n, paths, err)
	}
	return paths
}

func TestIncidentWindowAndPrivacy(t *testing.T) {
	r, id := setup(t)
	h := http.Header{"Authorization": {"PRIVATE"}, "X-Claude-Code-Session-Id": {todoID}}
	body := []byte(`{"system":"PRIVATE","metadata":{"user_id":"PRIVATE"},"tools":[{"name":"PRIVATE"}],"stream":true,"model":"claude-opus-PRIVATE","messages":[{"content":"PRIVATE"},{"content":[{"type":"tool_use","input":{"cmd":"PRIVATE"}},{"type":"image","data":"PRIVATE"},{"type":"PRIVATE"}]}]}`)
	var a *Attempt
	for i := 1; i <= 13; i++ {
		ctx := logging.WithRequestID(t.Context(), fmt.Sprintf("%08x", i))
		a = r.Begin(ctx, "acct", h, body, false)
		if i != 13 {
			a.Response(200)
		}
	}
	r.Begin(t.Context(), "other", nil, nil, true).Response(200)
	if len(r.history) != 2 || len(r.history["acct"]) != 10 {
		t.Fatal("wrong window size")
	}
	mem, err := json.Marshal(r.history)
	if err != nil || bytes.Contains(mem, []byte("PRIVATE")) {
		t.Fatal("unsafe history", err)
	}
	for range 11 {
		r.Begin(t.Context(), "acct", nil, nil, true).Response(200)
	}
	files(t, r, 0)
	a.Response(403)
	a.ErrorBody(403, []byte(denied))
	path := files(t, r, 1)[0]
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 || !strings.HasSuffix(path, ".age") {
		t.Fatal("bad file", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || bytes.Contains(raw, []byte("claude-opus")) {
		t.Fatal("not encrypted", err)
	}
	reader, err := age.Decrypt(bytes.NewReader(raw), id)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil || bytes.Contains(data, []byte("PRIVATE")) {
		t.Fatal("unsafe report", err)
	}
	var got report
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Requests) != 10 || got.Account != "acct" || got.Reason != "oauth_not_allowed_for_organization" {
		t.Fatal(string(data))
	}
	for i, v := range got.Requests {
		if v.Request != fmt.Sprintf("%08x", i+4) || v.CountTokens || v.Todo != todoID || v.At.IsZero() || v.Body.Model != "claude-opus" || v.Body.Tools != 1 || v.Body.Messages != 2 || v.Body.Blocks["tool_use"] != 1 || !v.Body.Stream || (v.Status == 403) != (i == 9) {
			t.Fatal(v)
		}
	}
}

func TestIncidentTriggers(t *testing.T) {
	r, _ := setup(t)
	for _, code := range []int{200, 400, 401, 429, 500} {
		r.Begin(t.Context(), "a", nil, nil, false).ErrorBody(code, []byte(denied))
	}
	for _, body := range []string{`{"error":{"message":"missing permission"}}`, `{"error":{"message":"not account_on_hold"}}`, `{"prompt":"account_suspended"}`, `bad json`} {
		r.Begin(t.Context(), "a", nil, nil, false).ErrorBody(403, []byte(body))
	}
	files(t, r, 0)
	for i, body := range []string{denied, `{"error":{"message":"OAuth authentication is currently not allowed for this organization."}}`, `{"error_description":"account_on_hold"}`, `{"error":{"code":"account_suspended"}}`} {
		r.Begin(t.Context(), "a", nil, nil, false).ErrorBody(403, []byte(body))
		files(t, r, i+1)
	}
}

func TestIncidentRetention(t *testing.T) {
	r, _ := setup(t)
	r.Begin(t.Context(), "a", nil, nil, false).ErrorBody(403, []byte(denied))
	path := files(t, r, 1)[0]
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	expires := info.ModTime().Add(24 * time.Hour)
	r.cleanup(expires.Add(-time.Nanosecond))
	files(t, r, 1)
	r.cleanup(expires)
	files(t, r, 0)
	r.cleanup(expires.Add(time.Second))
	if len(r.history) != 0 {
		t.Fatal("expired memory retained")
	}
	old := time.Now().Add(-25 * time.Hour)
	for _, name := range []string{path, path + ".unrelated", prefix + "notes.age", strings.TrimSuffix(path, ".age") + ".tmp"} {
		if !filepath.IsAbs(name) {
			name = filepath.Join(r.dir, name)
		}
		if err := os.WriteFile(name, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(name, old, old); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("CLIPROXY_INCIDENT_RECIPIENT", "")
	disabled, err := StartFromEnv(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if disabled.Begin(t.Context(), "a", nil, nil, false) != nil {
		t.Fatal("missing recipient must disable capture")
	}
	files(t, r, 2)
}

func TestIncidentDisabled(t *testing.T) {
	t.Setenv("CLIPROXY_INCIDENT_DIR", "")
	t.Setenv("CLIPROXY_INCIDENT_RECIPIENT", "")
	r, err := StartFromEnv(t.Context())
	if r != nil || err != nil {
		t.Fatal("expected opt-in")
	}
	r.Begin(t.Context(), "a", nil, nil, false).ErrorBody(403, []byte(denied))
	t.Setenv("CLIPROXY_INCIDENT_DIR", t.TempDir())
	t.Setenv("CLIPROXY_INCIDENT_RECIPIENT", "PRIVATE")
	if _, err := StartFromEnv(t.Context()); err == nil || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("bad key handling")
	}
}

func TestIncidentConcurrent(t *testing.T) {
	r, _ := setup(t)
	var wg sync.WaitGroup
	for i := range 80 {
		wg.Go(func() {
			a := r.Begin(t.Context(), fmt.Sprint(i%3), nil, nil, false)
			if i%10 == 0 {
				a.ErrorBody(403, []byte(denied))
			} else {
				a.Response(200)
			}
			r.cleanup(time.Now())
		})
	}
	wg.Wait()
	files(t, r, 8)
}

func TestIncidentDirectorySafety(t *testing.T) {
	r, _ := setup(t)
	if info, err := os.Stat(r.dir); err != nil || info.Mode().Perm() != 0700 {
		t.Fatal("expected private report directory", err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(r.dir, link); err != nil {
		t.Skip(err)
	}
	t.Setenv("CLIPROXY_INCIDENT_DIR", link)
	if _, err := StartFromEnv(t.Context()); err == nil {
		t.Fatal("accepted directory symlink")
	}
}

func TestIncidentMalformedAndOversized(t *testing.T) {
	for _, b := range [][]byte{[]byte(`{"model":"claude-opus-5",`), bytes.Repeat([]byte("x"), (8<<20)+1)} {
		got := summarize(b)
		if got.Bytes != len(b) || got.Model != "other" || got.Blocks != nil {
			t.Fatalf("unexpected summary: %+v", got)
		}
	}
}

func TestIncidentOrigin(t *testing.T) {
	const msg, block = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	for _, tc := range []struct {
		session, origin string
		want            [3]string
	}{
		{todoID, "", [3]string{todoID}},
		{"", todoID + "/" + msg + "/" + block, [3]string{todoID, msg, block}},
		{msg, todoID + "/" + msg + "/" + block, [3]string{todoID, msg, block}},
		{"PRIVATE", "", [3]string{}},
		{"", todoID + "/PRIVATE/" + block, [3]string{todoID, "", block}},
		{todoID, "PRIVATE", [3]string{todoID}},
		{todoID, "PRIVATE/" + msg + "/" + block, [3]string{todoID, msg, block}},
	} {
		h := http.Header{}
		h.Set("X-Claude-Code-Session-Id", tc.session)
		h.Set(OriginHeader, tc.origin)
		if got := origin(h); got != tc.want {
			t.Errorf("%+v: got %v", tc, got)
		}
	}
}
