package executor

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"filippo.io/age"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/incident"
)

func TestClaudeIncidentPaths(t *testing.T) {
	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "incidents")
	t.Setenv("CLIPROXY_INCIDENT_DIR", dir)
	t.Setenv("CLIPROXY_INCIDENT_RECIPIENT", id.Recipient().String())
	r, err := incident.StartFromEnv(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{}
	ex := NewClaudeExecutor(cfg).WithIncidents(r).WithConfig(cfg)
	auth := nativeToolSearchAuth(nil)
	auth.ID = "test-account"
	transport := roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{Request: req, StatusCode: 403, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"type":"permission_error","details":{"error_code":"oauth_not_allowed_for_organization"}}}`))}, nil
	})
	ctx := context.WithValue(t.Context(), "cliproxy.roundtripper", http.RoundTripper(transport))
	for i, send := range []nativeToolSearchSend{sendNativeToolSearchExecute, sendNativeToolSearchStream, sendNativeToolSearchCountTokens} {
		if err := send(t, ex, ctx, auth, "claude-sonnet-4-5", []byte(nativeToolSearchResponsesPayload), nil); err == nil {
			t.Fatal("403 was swallowed")
		}
		files, err := os.ReadDir(dir)
		if err != nil || len(files) != i+1 {
			t.Fatalf("path %d: files=%d err=%v", i, len(files), err)
		}
	}
}
