// device_token_test.go X-Device-Token 注入、5 级优先级、按号推送/目录、64KB 上限与 intl 隔离单测。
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

// TestDeviceTokenFromConfigOrFile_Overrides 优先级：file > auth > config。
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

// TestDeviceTokenFileTooLarge 文件超过当前上限（默认 64KiB）时忽略不注入。
func TestDeviceTokenFileTooLarge(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "device_token")
	if err := os.WriteFile(fp, []byte(strings.Repeat("x", GetDeviceTokenMaxLen()+100)), 0o600); err != nil {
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

// TestDeviceTokenFileAcceptsV3Length 新版 1266 字节与 30KB 令牌必须完整读取。
func TestDeviceTokenFileAcceptsV3Length(t *testing.T) {
	dir := t.TempDir()
	for _, total := range []int{1266, 30000} {
		fp := filepath.Join(dir, "device_token")
		want := "v3:" + strings.Repeat("A", total-3)
		if err := os.WriteFile(fp, []byte(want+"\n"), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		save := resetDeviceTokenFileCache(fp)
		c := &Client{DeviceTokenFile: fp}
		if got := c.resolveDeviceToken(&auth.Auth{UID: "u1"}); got != want {
			t.Errorf("total=%d resolveDeviceToken() len=%d want %d", total, len(got), len(want))
		}
		save()
	}
}

// TestDeviceTokenMaxLenDynamic 动态修改上限后立即生效，<=0 恢复默认 65536。
func TestDeviceTokenMaxLenDynamic(t *testing.T) {
	t.Cleanup(func() { SetDeviceTokenMaxLen(0) })
	if got := GetDeviceTokenMaxLen(); got != DefaultDeviceTokenMaxLen {
		t.Fatalf("default max len=%d want %d", got, DefaultDeviceTokenMaxLen)
	}
	if DefaultDeviceTokenMaxLen != 65536 {
		t.Fatalf("DefaultDeviceTokenMaxLen=%d want 65536", DefaultDeviceTokenMaxLen)
	}
	c := &Client{}
	c.SetDeviceTokenMaxLen(4096)
	if _, err := c.SetPushedDeviceToken("u1", "v3:"+strings.Repeat("X", 5000), time.Minute); err == nil {
		t.Fatal("4096 上限下应拒绝 5003B 令牌")
	}
	c.SetDeviceTokenMaxLen(65536)
	tok := "v3:" + strings.Repeat("X", 30000)
	if _, err := c.SetPushedDeviceToken("u1", tok, time.Minute); err != nil {
		t.Fatalf("65536 上限下应接受 30003B 令牌: %v", err)
	}
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "u1"}); got != tok {
		t.Fatalf("got len=%d want %d", len(got), len(tok))
	}
	c.SetDeviceTokenMaxLen(0)
	if got := GetDeviceTokenMaxLen(); got != 65536 {
		t.Fatalf("reset max len=%d want 65536", got)
	}
}

// TestDeviceTokenFileHotReloadOnMtime 文件 mtime 更新后无需等 TTL，立刻热读新令牌。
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
	if err := os.WriteFile(fp, []byte(strings.Repeat("z", GetDeviceTokenMaxLen()+100)), 0o600); err != nil {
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

// TestDeviceTokenPriorityAndPerUIDIsolation 验证 5 级优先级与 perUIDOnly 不回退防串号。
func TestDeviceTokenPriorityAndPerUIDIsolation(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "device_token")
	if err := os.WriteFile(fp, []byte("v3:singlefile\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	save := resetDeviceTokenFileCache(fp)
	defer save()

	c := &Client{
		DeviceToken:     "v3:cfg",
		DeviceTokenFile: fp,
	}
	u1 := &auth.Auth{UID: "u1", DeviceToken: "v3:auth1", Domain: "www.codebuddy.cn"}
	u2 := &auth.Auth{UID: "u2", DeviceToken: "v3:auth2", Domain: "www.codebuddy.cn"}

	// 无推送：单文件优先于账号和 config。
	if got := c.ResolveDeviceToken(u1); got != "v3:singlefile" {
		t.Fatalf("want singlefile, got %q", got)
	}
	// 推 u1：u1 命中按号推送，u2 仍走单文件。
	if _, err := c.SetPushedDeviceToken("u1", "v3:push-u1", 10*time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := c.ResolveDeviceToken(u1); got != "v3:push-u1" {
		t.Fatalf("u1 want push-u1, got %q", got)
	}
	if got := c.ResolveDeviceToken(u2); got != "v3:singlefile" {
		t.Fatalf("u2 want singlefile, got %q", got)
	}
	// 清掉文件：进入 perUIDOnly（有按号推送且无全局推送），u2 必须返回空（不回退 auth/config 防串用）。
	c.SetDeviceTokenConfig("v3:cfg", "", false)
	if got := c.ResolveDeviceToken(u2); got != "" {
		t.Fatalf("perUIDOnly 时 u2 不应回退静态兜底，got %q", got)
	}
	// 写入全局推送后：u1 仍优先按号推送，u2 命中全局推送。
	if _, err := c.SetPushedDeviceToken("", "v3:push-global", 10*time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := c.ResolveDeviceToken(u1); got != "v3:push-u1" {
		t.Fatalf("u1 want push-u1, got %q", got)
	}
	if got := c.ResolveDeviceToken(u2); got != "v3:push-global" {
		t.Fatalf("u2 want push-global, got %q", got)
	}
	if got := c.LoginDeviceToken(); got != "v3:push-global" {
		t.Fatalf("LoginDeviceToken want push-global, got %q", got)
	}
	// 清全部后回落到账号凭证与静态全局。
	c.ClearAllPushedDeviceTokens()
	if got := c.ResolveDeviceToken(u2); got != "v3:auth2" {
		t.Fatalf("u2 want auth2, got %q", got)
	}
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "u3", Domain: "www.codebuddy.cn"}); got != "v3:cfg" {
		t.Fatalf("u3 want cfg, got %q", got)
	}
}

// TestDeviceTokenDirectoryMode 按号目录模式：缺号严格不回退；登录查 default.txt。
func TestDeviceTokenDirectoryMode(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "u1.txt"), []byte("v3:dir-u1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "u2"), []byte("v3:dir-u2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "default.txt"), []byte("v3:dir-default\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	save := resetDeviceTokenFileCache(dir)
	defer save()

	c := &Client{DeviceToken: "v3:cfg", DeviceTokenFile: dir}
	if _, err := c.SetPushedDeviceToken("", "v3:push-global", time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "u1", Domain: "www.codebuddy.cn"}); got != "v3:dir-u1" {
		t.Fatalf("u1 got %q", got)
	}
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "u2", Domain: "www.codebuddy.cn"}); got != "v3:dir-u2" {
		t.Fatalf("u2 got %q", got)
	}
	// 缺号严格不回退到 global push / auth / config。
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "missing", DeviceToken: "v3:auth", Domain: "www.codebuddy.cn"}); got != "" {
		t.Fatalf("missing uid in dir mode must return empty, got %q", got)
	}
	// 路径穿越 UID 也返回空。
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "../default", Domain: "www.codebuddy.cn"}); got != "" {
		t.Fatalf("traversal uid must return empty, got %q", got)
	}
	if got := c.LoginDeviceToken(); got != "v3:dir-default" {
		t.Fatalf("LoginDeviceToken want dir-default, got %q", got)
	}
	st := c.DeviceTokenStatus()
	if st.Mode != "push_global" || st.TokenLen != len("v3:push-global") {
		t.Fatalf("unexpected status: %+v", st)
	}
}

// TestDeviceTokenTTLExpiryAndClear 过期条目自动淘汰；单号删除不影响全局与其他号。
func TestDeviceTokenTTLExpiryAndClear(t *testing.T) {
	c := &Client{}
	if _, err := c.SetPushedDeviceToken("u1", "v3:exp", 40*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetPushedDeviceToken("u2", "v3:keep", time.Minute); err != nil {
		t.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond)
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "u1"}); got != "" {
		t.Fatalf("expired token should be dropped, got %q", got)
	}
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "u2"}); got != "v3:keep" {
		t.Fatalf("u2 should remain, got %q", got)
	}
	c.ClearPushedDeviceToken("u2")
	if got := c.ResolveDeviceToken(&auth.Auth{UID: "u2"}); got != "" {
		t.Fatalf("cleared u2 should be empty, got %q", got)
	}
}

// TestDeviceTokenIntlIsolation 国际版账号默认不发 X-Device-Token，开启开关后才发。
func TestDeviceTokenIntlIsolation(t *testing.T) {
	oldGlobal := auth.GlobalEnabled()
	auth.SetGlobalEnabled(true)
	t.Cleanup(func() { auth.SetGlobalEnabled(oldGlobal) })

	c := &Client{}
	if _, err := c.SetPushedDeviceToken("cn1", "v3:cn-tok", time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetPushedDeviceToken("gl1", "v3:gl-tok", time.Minute); err != nil {
		t.Fatal(err)
	}
	cn := &auth.Auth{UID: "cn1", Domain: "www.codebuddy.cn"}
	gl := &auth.Auth{UID: "gl1", Domain: "www.workbuddy.ai"}

	if got := c.ResolveDeviceToken(cn); got != "v3:cn-tok" {
		t.Fatalf("cn got %q want v3:cn-tok", got)
	}
	if got := c.ResolveDeviceToken(gl); got != "" {
		t.Fatalf("global with intl=false must be empty, got %q", got)
	}
	c.SetDeviceTokenConfig("", "", true)
	if got := c.ResolveDeviceToken(gl); got != "v3:gl-tok" {
		t.Fatalf("global with intl=true got %q want v3:gl-tok", got)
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

// resetDeviceTokenFileCache 清空全局多路径文件缓存并返回恢复函数。
func resetDeviceTokenFileCache(_ string) (restore func()) {
	dtFileCache.mu.Lock()
	orig := dtFileCache.entries
	dtFileCache.entries = map[string]dtFileEntry{}
	dtFileCache.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			dtFileCache.mu.Lock()
			dtFileCache.entries = orig
			dtFileCache.mu.Unlock()
		})
	}
}
