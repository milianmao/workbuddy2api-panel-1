// device_token_test.go X-Device-Token 注入 + 文件兜底读取（4KB / mtime 热读）单测。
package upstream

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
)

// TestDeviceTokenInjected_WhenSet auth.Auth.DeviceToken 非空时 chat/billing 请求均注入。
func TestDeviceTokenInjected_WhenSet(t *testing.T) {
	a := &auth.Auth{AccessToken: "at", UID: "u1", DeviceToken: "tok-from-auth"}
	for _, tc := range []struct {
		name     string
		apply    func(c *Client, req *http.Request)
		wantPath string
	}{
		{"chat", func(c *Client, req *http.Request) { c.ChatHeaders(req, a, "", ChatMeta{}) }, "/v2/chat/completions"},
		{"billing", func(c *Client, req *http.Request) { c.BillingHeaders(req, a) }, "/v2/report"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("X-Device-Token")
				w.WriteHeader(200)
				_, _ = w.Write([]byte(`{"code":0}`))
			}))
			defer srv.Close()
			c := &Client{
				HTTP:          srv.Client(),
				ChatHTTP:      srv.Client(),
				ChatBaseCN:    srv.URL,
				BillingBaseCN: srv.URL,
			}
			req, _ := http.NewRequest(http.MethodPost, srv.URL+tc.wantPath, nil)
			tc.apply(c, req)
			resp, err := c.HTTP.Do(req)
			if err != nil {
				t.Fatalf("do: %v", err)
			}
			resp.Body.Close()
			if got != "tok-from-auth" {
				t.Errorf("X-Device-Token = %q want %q", got, "tok-from-auth")
			}
		})
	}
}

// TestDeviceTokenNotInjected_WhenEmpty 所有来源皆空时不注入该头。
func TestDeviceTokenNotInjected_WhenEmpty(t *testing.T) {
	a := &auth.Auth{AccessToken: "at", UID: "u1"}
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Device-Token")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":0}`))
	}))
	defer srv.Close()
	c := &Client{
		HTTP:          srv.Client(),
		ChatHTTP:      srv.Client(),
		ChatBaseCN:    srv.URL,
		BillingBaseCN: srv.URL,
	}
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v2/chat/completions", nil)
	c.ChatHeaders(req, a, "", ChatMeta{})
	resp, err := c.HTTP.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	resp.Body.Close()
	if got != "" {
		t.Errorf("X-Device-Token = %q want empty (not injected)", got)
	}
}

// TestDeviceTokenFromConfigOrFile_Overrides 优先级：配置了 DeviceTokenFile 且可读时文件优先
// （外部供给器刷新，最新）；未配置/读不到才回落 auth > config（issue #438）。
func TestDeviceTokenFromConfigOrFile_Overrides(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "device_token")
	if err := os.WriteFile(fp, []byte("tok-from-file\n"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	missing := filepath.Join(dir, "missing_device_token")

	cases := []struct {
		name string
		auth string
		cfg  string
		file string
		want string
	}{
		{"file_over_auth", "tok-auth", "tok-config", fp, "tok-from-file"},
		{"file_fallback_when_missing", "tok-auth", "tok-config", missing, "tok-auth"},
		{"auth_over_config", "tok-auth", "tok-config", "", "tok-auth"},
		{"config_when_auth_empty", "", "tok-config", "", "tok-config"},
		{"file_when_auth_and_config_empty", "", "", fp, "tok-from-file"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			save := resetDeviceTokenFileCache(tc.file)
			defer save()
			a := &auth.Auth{AccessToken: "at", UID: "u1", DeviceToken: tc.auth}
			var got string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("X-Device-Token")
				w.WriteHeader(200)
				_, _ = w.Write([]byte(`{"code":0}`))
			}))
			defer srv.Close()
			c := &Client{
				HTTP:            srv.Client(),
				ChatHTTP:        srv.Client(),
				ChatBaseCN:      srv.URL,
				BillingBaseCN:   srv.URL,
				DeviceToken:     tc.cfg,
				DeviceTokenFile: tc.file,
			}
			req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v2/chat/completions", nil)
			c.ChatHeaders(req, a, "", ChatMeta{})
			resp, err := c.HTTP.Do(req)
			if err != nil {
				t.Fatalf("do: %v", err)
			}
			resp.Body.Close()
			if got != tc.want {
				t.Errorf("X-Device-Token = %q want %q", got, tc.want)
			}
		})
	}
}

// TestDeviceTokenFileTooLarge 文件超过 4KB（4096B）时忽略不注入。
func TestDeviceTokenFileTooLarge(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "device_token")
	if err := os.WriteFile(fp, []byte(strings.Repeat("x", DeviceTokenFileMaxLen+1)), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	save := resetDeviceTokenFileCache(fp)
	defer save()
	a := &auth.Auth{AccessToken: "at", UID: "u1"}
	c := &Client{DeviceTokenFile: fp}
	if tok := c.resolveDeviceToken(a); tok != "" {
		t.Errorf("resolveDeviceToken() = %q want empty (file too large)", tok)
	}
}

// TestDeviceTokenFileAcceptsV3Length 新版 1266 字节 v3 令牌必须完整读取。
func TestDeviceTokenFileAcceptsV3Length(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "device_token")
	want := "v3:" + strings.Repeat("A", 1263) // 1266 bytes
	if err := os.WriteFile(fp, []byte(want+"\n"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	save := resetDeviceTokenFileCache(fp)
	defer save()
	c := &Client{DeviceTokenFile: fp}
	if got := c.resolveDeviceToken(&auth.Auth{UID: "u1"}); got != want {
		t.Errorf("resolveDeviceToken() len=%d want %d", len(got), len(want))
	}
}

// TestDeviceTokenFileHotReloadOnMtime 文件 mtime 更新后无需等 5 分钟 TTL，立刻热读新令牌。
func TestDeviceTokenFileHotReloadOnMtime(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "device_token")
	tokA := "v3:" + strings.Repeat("A", 1200)
	tokB := "v3:" + strings.Repeat("B", 1200)
	now := time.Now().Truncate(time.Second)
	if err := os.WriteFile(fp, []byte(tokA), 0o600); err != nil {
		t.Fatalf("write A: %v", err)
	}
	if err := os.Chtimes(fp, now, now); err != nil {
		t.Fatalf("chtimes A: %v", err)
	}
	save := resetDeviceTokenFileCache(fp)
	defer save()
	c := &Client{DeviceTokenFile: fp}
	if got := c.resolveDeviceToken(&auth.Auth{UID: "u1"}); got != tokA {
		t.Fatalf("first read got len=%d want tokA", len(got))
	}
	if err := os.WriteFile(fp, []byte(tokB), 0o600); err != nil {
		t.Fatalf("write B: %v", err)
	}
	next := now.Add(2 * time.Second)
	if err := os.Chtimes(fp, next, next); err != nil {
		t.Fatalf("chtimes B: %v", err)
	}
	if got := c.resolveDeviceToken(&auth.Auth{UID: "u1"}); got != tokB {
		t.Fatalf("hot reload got %q want tokB", got[:min(12, len(got))])
	}
}

// TestDeviceTokenFileRecoversAfterTooLarge 超大文件返回空后，恢复为合法 1258B 令牌立刻生效。
func TestDeviceTokenFileRecoversAfterTooLarge(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "device_token")
	now := time.Now().Truncate(time.Second)
	if err := os.WriteFile(fp, []byte(strings.Repeat("z", 5000)), 0o600); err != nil {
		t.Fatalf("write oversized: %v", err)
	}
	if err := os.Chtimes(fp, now, now); err != nil {
		t.Fatalf("chtimes oversized: %v", err)
	}
	save := resetDeviceTokenFileCache(fp)
	defer save()
	c := &Client{DeviceTokenFile: fp}
	if got := c.resolveDeviceToken(&auth.Auth{UID: "u1"}); got != "" {
		t.Fatalf("oversized got %q want empty", got)
	}
	want := "v3:" + strings.Repeat("C", 1255) // 1258 bytes
	if err := os.WriteFile(fp, []byte(want), 0o600); err != nil {
		t.Fatalf("write valid: %v", err)
	}
	next := now.Add(2 * time.Second)
	if err := os.Chtimes(fp, next, next); err != nil {
		t.Fatalf("chtimes valid: %v", err)
	}
	if got := c.resolveDeviceToken(&auth.Auth{UID: "u1"}); got != want {
		t.Fatalf("recovery got len=%d want %d", len(got), len(want))
	}
}

// TestDeviceTokenInjected_AllRPCPaths 验证 chat/billing/refresh/presence 及全部 RPC 路径均注入 X-Device-Token。
func TestDeviceTokenInjected_AllRPCPaths(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "device_token")
	want := "v3:" + strings.Repeat("D", 1255) // 1258 bytes
	if err := os.WriteFile(fp, []byte(want+"\n"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	save := resetDeviceTokenFileCache(fp)
	defer save()

	var mu sync.Mutex
	seen := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = r.Header.Get("X-Device-Token")
		mu.Unlock()
		w.WriteHeader(200)
		switch r.URL.Path {
		case "/v2/chat/busy":
			_, _ = w.Write([]byte(`{"code":0,"data":[]}`))
		case "/v3/config":
			_, _ = w.Write([]byte(`{"code":0,"data":{"models":[{"id":"m1"}]}}`))
		default:
			_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
		}
	}))
	defer srv.Close()

	a := &auth.Auth{AccessToken: "at", RefreshToken: "rt", UID: "u1", Domain: "www.workbuddy.cn"}
	c := &Client{
		HTTP:            srv.Client(),
		ChatHTTP:        srv.Client(),
		ChatBaseCN:      srv.URL,
		BillingBaseCN:   srv.URL,
		WebBaseCN:       srv.URL,
		DeviceTokenFile: fp,
	}

	// 直接头构造器
	headerCases := []struct {
		name  string
		path  string
		apply func(req *http.Request)
	}{
		{"ChatHeaders", "/hdr/chat", func(req *http.Request) { c.ChatHeaders(req, a, "", ChatMeta{}) }},
		{"BillingHeaders", "/hdr/billing", func(req *http.Request) { c.BillingHeaders(req, a) }},
		{"RefreshHeaders", "/hdr/refresh", func(req *http.Request) { c.RefreshHeaders(req, a) }},
		{"PresenceHeaders", "/hdr/presence", func(req *http.Request) { c.PresenceHeaders(req, a, nil) }},
		{"CommonHeaders", "/hdr/common", func(req *http.Request) { c.CommonHeaders(req, a) }},
	}
	for _, tc := range headerCases {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+tc.path, nil)
		tc.apply(req)
		if got := req.Header.Get("X-Device-Token"); got != want {
			t.Errorf("%s X-Device-Token len=%d want %d", tc.name, len(got), len(want))
		}
	}

	// 真实 RPC 调用路径
	if _, err := c.ModelBusy(a, []string{"hy3"}); err != nil {
		t.Fatalf("ModelBusy: %v", err)
	}
	if _, _, err := c.fetchV3ConfigModelMap(a, ""); err != nil {
		t.Fatalf("fetchV3ConfigModelMap: %v", err)
	}
	if err := c.ReportChatActivityModel(a, "c1", "r1", "m1", "M1"); err != nil {
		t.Fatalf("ReportChatActivityModel: %v", err)
	}
	if err := c.ReportDesktopEvent(a, DesktopEvent{"eventCode": "ev"}); err != nil {
		t.Fatalf("ReportDesktopEvent: %v", err)
	}
	if err := c.SetAppearanceTheme(a, "light"); err != nil {
		t.Fatalf("SetAppearanceTheme: %v", err)
	}
	if err := c.ReportWebEvent(a, "ev", "https://example.invalid", "id", "name"); err != nil {
		t.Fatalf("ReportWebEvent: %v", err)
	}
	if _, err := c.marketExpertList(a, map[string]any{"page": 1}); err != nil {
		t.Fatalf("marketExpertList: %v", err)
	}
	wreq, err := c.webReq(t.Context(), a, http.MethodGet, srv.URL+"/console/as/conversations", nil)
	if err != nil {
		t.Fatalf("webReq: %v", err)
	}
	if got := wreq.Header.Get("X-Device-Token"); got != want {
		t.Errorf("webReq X-Device-Token len=%d want %d", len(got), len(want))
	}

	wantPaths := []string{
		"/v2/chat/busy",
		"/v3/config",
		"/v2/report",
		"/v2/user-asset/appearance/set",
		"/portal/operation-platform/market/expert/list",
	}
	for _, p := range wantPaths {
		mu.Lock()
		got := seen[p]
		mu.Unlock()
		if got != want {
			t.Errorf("path %s X-Device-Token len=%d want %d", p, len(got), len(want))
		}
	}
}

// resetDeviceTokenFileCache 替换全局 device token 文件缓存并返回恢复函数。
func resetDeviceTokenFileCache(path string) (restore func()) {
	dtFileCache.mu.Lock()
	orig := *dtFileCache
	dtFileCache.path = path
	dtFileCache.token = ""
	dtFileCache.modTime = time.Time{}
	dtFileCache.size = 0
	dtFileCache.loaded = false
	dtFileCache.readAt = time.Time{}
	dtFileCache.lastErr = nil
	dtFileCache.lastWarnAt = time.Time{}
	dtFileCache.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			dtFileCache.mu.Lock()
			dtFileCache.path = orig.path
			dtFileCache.token = orig.token
			dtFileCache.modTime = orig.modTime
			dtFileCache.size = orig.size
			dtFileCache.loaded = orig.loaded
			dtFileCache.readAt = orig.readAt
			dtFileCache.lastErr = orig.lastErr
			dtFileCache.lastWarnAt = orig.lastWarnAt
			dtFileCache.mu.Unlock()
		})
	}
}
