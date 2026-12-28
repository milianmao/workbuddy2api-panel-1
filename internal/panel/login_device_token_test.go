package panel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/loginsite"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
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
	if err := os.WriteFile(over, []byte(strings.Repeat("B", upstream.GetDeviceTokenMaxLen()+100)), 0o600); err != nil {
		t.Fatalf("write oversized token file: %v", err)
	}
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", over)
	if got := loginDeviceToken(); got != "" {
		t.Fatalf("oversized token file must be rejected, got len=%d", len(got))
	}
}

func TestLoginDeviceTokenIntlAndPushReuse(t *testing.T) {
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "")
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", "")
	up := &upstream.Client{}
	if _, err := up.SetPushedDeviceToken("", "v3:global-login-tok", time.Minute); err != nil {
		t.Fatal(err)
	}
	p := New(Config{Upstream: up})
	cnSite := loginsite.ForRealm(loginsite.RealmCN)
	glSite := loginsite.ForRealm(loginsite.RealmGlobal)

	if got := p.deviceTokenFor(cnSite); got != "v3:global-login-tok" {
		t.Fatalf("CN login should reuse global push, got %q", got)
	}
	if got := p.deviceTokenFor(glSite); got != "" {
		t.Fatalf("Global login with intl=false must be empty, got %q", got)
	}
	up.SetDeviceTokenConfig("", "", true)
	if got := p.deviceTokenFor(glSite); got != "v3:global-login-tok" {
		t.Fatalf("Global login with intl=true should get global push, got %q", got)
	}
}

// TestLoginSendsAndStoresDeviceToken issue #438：配置了设备令牌（环境变量或
// upstream.device_token_file，含 1253B v3 令牌）时，登录 state/token 端点都要带
// X-Device-Token，且新号落盘带 device_token，避免「从签发那一刻就是无设备 session」。
func TestLoginSendsAndStoresDeviceToken(t *testing.T) {
	v3FileTok := "v3:" + strings.Repeat("F", 1250) // 1253 bytes (> 1024B)
	for _, tc := range []struct {
		name     string
		envTok   string
		fileTok  string
		wantSend string
	}{
		{"env", "v3:env-token", "", "v3:env-token"},
		{"upstream_file", "", v3FileTok, v3FileTok},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", tc.envTok)
			t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", "")

			var mu sync.Mutex
			got := map[string]string{}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				got[r.URL.Path] = r.Header.Get("X-Device-Token")
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				base := "http://" + r.Host
				switch {
				case strings.HasSuffix(r.URL.Path, "/v2/plugin/auth/state"):
					fmt.Fprintf(w, `{"code":0,"msg":"OK","data":{"state":"st-dev","authUrl":"%s/login?state=st-dev"}}`, base)
				case strings.HasSuffix(r.URL.Path, "/v2/plugin/auth/token"):
					fmt.Fprint(w, `{"code":0,"msg":"OK","data":{"accessToken":"at-1","refreshToken":"rt-1","expiresIn":3600}}`)
				case strings.HasSuffix(r.URL.Path, "/v2/plugin/account"):
					fmt.Fprint(w, `{"code":0,"msg":"OK","data":{"uid":"uid-dev-1","nickname":"dev"}}`)
				default:
					fmt.Fprint(w, `{"code":50000,"msg":"unsupported in test"}`)
				}
			}))
			t.Cleanup(srv.Close)
			withTestSite(t, srv.URL, loginsite.SiteCN)

			m, err := proxypool.New(filepath.Join(t.TempDir(), "proxy-pool.json"), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(m.Close)
			origLoginHTTP := loginHTTP
			loginHTTP = &http.Client{Timeout: 5 * time.Second}
			t.Cleanup(func() { loginHTTP = origLoginHTTP })

			up := &upstream.Client{
				HTTP:          &http.Client{Timeout: 5 * time.Second},
				ChatBaseCN:    srv.URL,
				BillingBaseCN: srv.URL,
				WebBaseCN:     srv.URL,
			}
			if tc.fileTok != "" {
				fp := filepath.Join(t.TempDir(), "device_token")
				if err := os.WriteFile(fp, []byte(tc.fileTok+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				up.DeviceTokenFile = fp
			}
			authDir := filepath.Join(t.TempDir(), "auths")
			p := New(Config{Pool: pool.New(""), ProxyPool: m, Upstream: up, AuthDir: authDir})

			rec := httptest.NewRecorder()
			p.loginStart(rec, httptest.NewRequest("POST", "/panel/api/login/start", strings.NewReader(`{"site":"cn"}`)))
			if rec.Code != http.StatusOK {
				t.Fatalf("login/start code=%d body=%s", rec.Code, rec.Body)
			}
			rec = httptest.NewRecorder()
			p.loginPoll(rec, httptest.NewRequest("GET", "/panel/api/login/poll?state=st-dev", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("login/poll code=%d body=%s", rec.Code, rec.Body)
			}
			var done map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &done)
			if done["done"] != true {
				t.Fatalf("登录未完成: %s", rec.Body)
			}

			for path, tok := range got {
				if strings.HasSuffix(path, "/v2/plugin/auth/state") || strings.HasSuffix(path, "/v2/plugin/auth/token") {
					if tok != tc.wantSend {
						t.Errorf("%s X-Device-Token = %q (len=%d) want %q (len=%d)", path, tok, len(tok), tc.wantSend, len(tc.wantSend))
					}
				}
			}
			if len(got) < 3 {
				t.Errorf("应至少看到 state/token/account 三个端点，实际 %v", got)
			}
			raw, err := os.ReadFile(filepath.Join(authDir, "workbuddy-uid-dev-1.json"))
			if err != nil {
				t.Fatalf("读取落盘 auth: %v", err)
			}
			if !strings.Contains(string(raw), tc.wantSend) {
				t.Errorf("落盘 auth 未保存 device_token: %s", raw)
			}
		})
	}
}
