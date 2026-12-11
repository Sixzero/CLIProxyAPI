package antigravity

import (
	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"net/http"
	"runtime"
	"strings"
	"testing"
)

func TestConfiguredHubPlatform(t *testing.T) {
	// FORK: the default (unset) platform is the host os/arch, like the native agy CLI.
	for _, tc := range []struct{ platform, os, arch string }{{"", runtime.GOOS, runtime.GOARCH}, {"windows/amd64", "windows", "amd64"}, {"host", runtime.GOOS, runtime.GOARCH}} {
		cfg := &config.Config{}
		cfg.Antigravity.UserAgentPlatform = tc.platform
		svc := NewAntigravityAuth(cfg, &http.Client{})
		for _, ua := range []string{svc.shortUserAgent(), svc.onboardUserAgent()} {
			if !strings.Contains(ua, "os_type="+tc.os+"; arch="+tc.arch) {
				t.Errorf("platform=%q UA=%q", tc.platform, ua)
			}
		}
	}
}
