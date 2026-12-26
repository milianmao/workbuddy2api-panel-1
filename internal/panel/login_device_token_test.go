package panel

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/loginsite"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

func TestLoginStartReusesUpstreamDeviceTokenFile(t *testing.T) {
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "")
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", "")

	tok := "v3:" + strings.Repeat("A", 1250)
	tokPath := filepath.Join(t.TempDir(), "device_token")
	if err := os.WriteFile(tokPath, []byte(tok+"\n"), 0o600); err != nil {
		t.Fatalf("write token file: %v", err)
	}

	var gotToken string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/v2/plugin/auth/state") {
			gotToken = r.Header.Get("X-Device-Token")
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"code":0,"msg":"OK","data":{"state":"st-1","authUrl":"http://%s/login?state=st-1"}}`, r.Host)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	siteID := loginsite.ForRealm("cn").ID
	withTestSite(t, srv.URL, siteID)

	up := &upstream.Client{DeviceTokenFile: tokPath}
	p := New(Config{Upstream: up})

	rec := httptest.NewRecorder()
	p.loginStart(rec, httptest.NewRequest(http.MethodPost, "/panel/api/login/start", strings.NewReader(`{}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotToken != tok {
		t.Fatalf("expected reused 1253B token, got len=%d", len(gotToken))
	}

	// CODEBUDDY_LOGIN_DEVICE_TOKEN 环境变量仍优先覆盖。
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "v3:ENVOVERRIDE")
	rec2 := httptest.NewRecorder()
	p.loginStart(rec2, httptest.NewRequest(http.MethodPost, "/panel/api/login/start", strings.NewReader(`{}`)))
	if rec2.Code != http.StatusOK {
		t.Fatalf("override code=%d body=%s", rec2.Code, rec2.Body.String())
	}
	if gotToken != "v3:ENVOVERRIDE" {
		t.Fatalf("expected env override, got %q", gotToken)
	}
}

func TestLoginDeviceTokenFileMaxLen(t *testing.T) {
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "")
	over := filepath.Join(t.TempDir(), "device_token_big")
	if err := os.WriteFile(over, []byte(strings.Repeat("B", upstream.DeviceTokenFileMaxLen+1)), 0o600); err != nil {
		t.Fatalf("write oversized token file: %v", err)
	}
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", over)
	if got := loginDeviceToken(); got != "" {
		t.Fatalf("oversized token file must be rejected, got len=%d", len(got))
	}
}
