package panel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

func TestDeviceTokenAPI_AuthRequired(t *testing.T) {
	up := &upstream.Client{}
	p := New(Config{APIKey: "secret-key", Upstream: up})

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/panel/api/device_token", ""},
		{http.MethodPut, "/panel/api/device_token", `{"token":"v3:abc"}`},
		{http.MethodPost, "/panel/api/device_token", `{"device_token":"v3:abc"}`},
		{http.MethodDelete, "/panel/api/device_token", ""},
		{http.MethodPost, "/panel/api/device_token/refresh", ""},
		{http.MethodPut, "/panel/api/accounts/u1/device_token", `{"token":"v3:abc"}`},
		{http.MethodDelete, "/panel/api/accounts/u1/device_token", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		rec := httptest.NewRecorder()
		p.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without key: code=%d want 401", tc.method, tc.path, rec.Code)
		}
	}
}

func TestDeviceTokenAPI_ValidationAndDynamicBodyLimit(t *testing.T) {
	t.Cleanup(func() { upstream.SetDeviceTokenMaxLen(0) })
	p := New(Config{APIKey: "k", Upstream: &upstream.Client{}})

	badBodies := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"empty_put", http.MethodPut, "/panel/api/device_token", `{"token":"   "}`},
		{"empty_post", http.MethodPost, "/panel/api/device_token", `{"device_token":"   "}`},
		{"too_large_token", http.MethodPut, "/panel/api/device_token", `{"token":"` + strings.Repeat("a", upstream.GetDeviceTokenMaxLen()+1) + `"}`},
		{"crlf", http.MethodPut, "/panel/api/device_token", `{"token":"v3:abc\r\nX-Evil: 1"}`},
		{"lf", http.MethodPost, "/panel/api/device_token", `{"device_token":"v3:abc\ndef"}`},
		{"ttl_neg", http.MethodPut, "/panel/api/device_token", `{"token":"v3:abc","ttl_seconds":-1}`},
		{"ttl_over", http.MethodPut, "/panel/api/device_token", `{"token":"v3:abc","ttl_seconds":90000}`},
		{"bad_uid", http.MethodPut, "/panel/api/accounts/bad.uid/device_token", `{"token":"v3:abc"}`},
		{"bad_json", http.MethodPut, "/panel/api/device_token", `{not-json`},
	}
	for _, tc := range badBodies {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			r.Header.Set("Authorization", "Bearer k")
			w := httptest.NewRecorder()
			p.ServeHTTP(w, r)
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s: code=%d want 400 body=%s", tc.name, w.Code, w.Body.String())
			}
		})
	}

	// 30KB 令牌在默认 64KiB 上限下正常入槽（动态 body 上限 = 64KiB + 8KiB）。
	tok30k := "v3:" + strings.Repeat("K", 30000)
	req := httptest.NewRequest(http.MethodPut, "/panel/api/accounts/u30k/device_token", strings.NewReader(`{"token":"`+tok30k+`","ttl_seconds":660}`))
	req.Header.Set("Authorization", "Bearer k")
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("30KB PUT code=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), tok30k) {
		t.Fatal("PUT response leaked full token")
	}
	// 动态收紧上限到 4096 后，5KB 令牌被拒。
	upstream.SetDeviceTokenMaxLen(4096)
	reqSmall := httptest.NewRequest(http.MethodPut, "/panel/api/device_token", strings.NewReader(`{"token":"v3:`+strings.Repeat("S", 5000)+`"}`))
	reqSmall.Header.Set("Authorization", "Bearer k")
	recSmall := httptest.NewRecorder()
	p.ServeHTTP(recSmall, reqSmall)
	if recSmall.Code != http.StatusBadRequest {
		t.Fatalf("4096 limit should reject 5KB token, got %d body=%s", recSmall.Code, recSmall.Body.String())
	}
}

func TestDeviceTokenAPI_PerAccountGlobalDeleteRefresh(t *testing.T) {
	up := &upstream.Client{}
	pl := pool.New("")
	defer pl.Close()
	authFile := filepath.Join(t.TempDir(), "workbuddy-u1.json")
	if err := os.WriteFile(authFile, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	pl.Add(&auth.Auth{UID: "u1", FilePath: authFile, Domain: "www.codebuddy.cn"})
	p := New(Config{APIKey: "k", Pool: pl, Upstream: up})

	call := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer k")
		w := httptest.NewRecorder()
		p.ServeHTTP(w, r)
		return w
	}

	// 按号推送 u1 + u2。
	if w := call(http.MethodPut, "/panel/api/accounts/u1/device_token", `{"token":"v3:tok-u1","ttl_seconds":660}`); w.Code != http.StatusOK {
		t.Fatalf("PUT u1 code=%d body=%s", w.Code, w.Body.String())
	}
	if w := call(http.MethodPut, "/panel/api/accounts/u2/device_token", `{"token":"v3:tok-u2","ttl_seconds":660}`); w.Code != http.StatusOK {
		t.Fatalf("PUT u2 code=%d body=%s", w.Code, w.Body.String())
	}
	if got := up.ResolveDeviceToken(&auth.Auth{UID: "u1", Domain: "www.codebuddy.cn"}); got != "v3:tok-u1" {
		t.Fatalf("u1 got %q", got)
	}
	if got := up.ResolveDeviceToken(&auth.Auth{UID: "u3", Domain: "www.codebuddy.cn"}); got != "" {
		t.Fatalf("perUIDOnly u3 must be empty, got %q", got)
	}
	getW := call(http.MethodGet, "/panel/api/device_token", "")
	if getW.Code != http.StatusOK {
		t.Fatalf("GET status code=%d", getW.Code)
	}
	var st upstream.DeviceTokenStatus
	if err := json.Unmarshal(getW.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Mode != "push_per_account" || st.PushedAccounts != 2 || !st.Ready || st.MaxLen != upstream.DefaultDeviceTokenMaxLen {
		t.Fatalf("unexpected status: %+v", st)
	}

	// 全局推送。
	if w := call(http.MethodPut, "/panel/api/device_token", `{"token":"v3:tok-global","ttl_seconds":660}`); w.Code != http.StatusOK {
		t.Fatalf("PUT global code=%d body=%s", w.Code, w.Body.String())
	}
	if got := up.ResolveDeviceToken(&auth.Auth{UID: "u3", Domain: "www.codebuddy.cn"}); got != "v3:tok-global" {
		t.Fatalf("u3 should hit global push, got %q", got)
	}

	// 删除账号 u1 自动清理其内存推送令牌。
	if w := call(http.MethodPost, "/panel/api/accounts/u1/remove", ""); w.Code != http.StatusOK {
		t.Fatalf("remove u1 code=%d body=%s", w.Code, w.Body.String())
	}
	if got := up.ResolveDeviceToken(&auth.Auth{UID: "u1", Domain: "www.codebuddy.cn"}); got != "v3:tok-global" {
		t.Fatalf("removed u1 token should be cleared (falling back to global), got %q", got)
	}

	// DELETE 单号 u2。
	if w := call(http.MethodDelete, "/panel/api/accounts/u2/device_token", ""); w.Code != http.StatusOK {
		t.Fatalf("DELETE u2 code=%d", w.Code)
	}
	if w := call(http.MethodPost, "/panel/api/device_token/refresh", ""); w.Code != http.StatusOK {
		t.Fatalf("POST refresh code=%d", w.Code)
	}
	// DELETE ?all=1 清空全部。
	if w := call(http.MethodDelete, "/panel/api/device_token?all=1", ""); w.Code != http.StatusOK {
		t.Fatalf("DELETE all code=%d", w.Code)
	}
	if got := up.ResolveDeviceToken(&auth.Auth{UID: "u3", Domain: "www.codebuddy.cn"}); got != "" {
		t.Fatalf("after delete all u3 must be empty, got %q", got)
	}
}

func TestDeviceTokenAPI_LegacyPostCompatibility(t *testing.T) {
	// 无 device_token_file 时旧版 POST 也能写入内存推送槽。
	upMem := &upstream.Client{}
	pMem := New(Config{APIKey: "k", Upstream: upMem})
	reqMem := httptest.NewRequest(http.MethodPost, "/panel/api/device_token", strings.NewReader(`{"device_token":"v3:mem-only"}`))
	reqMem.Header.Set("Authorization", "Bearer k")
	recMem := httptest.NewRecorder()
	pMem.ServeHTTP(recMem, reqMem)
	if recMem.Code != http.StatusOK {
		t.Fatalf("mem-only POST code=%d body=%s", recMem.Code, recMem.Body.String())
	}
	if got := upMem.ResolveDeviceToken(&auth.Auth{UID: "u1", Domain: "www.codebuddy.cn"}); got != "v3:mem-only" {
		t.Fatalf("mem-only resolved %q", got)
	}

	// 配置了单文件时同步原子落盘 + 返回旧版字段 + 绝不泄露正文。
	fp := filepath.Join(t.TempDir(), "nested", "device_token")
	up := &upstream.Client{DeviceTokenFile: fp}
	p := New(Config{APIKey: "k", Upstream: up})

	tok := "v3:" + strings.Repeat("B", 1263) // 总长 1266B
	postReq := httptest.NewRequest(http.MethodPost, "/panel/api/device_token", strings.NewReader(`{"device_token":"`+tok+`"}`))
	postReq.Header.Set("Authorization", "Bearer k")
	postRec := httptest.NewRecorder()
	p.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST code=%d body=%s", postRec.Code, postRec.Body.String())
	}
	if strings.Contains(postRec.Body.String(), tok) {
		t.Fatal("POST response leaked full token")
	}
	var legacyResp struct {
		OK        bool   `json:"ok"`
		Length    int    `json:"length"`
		Prefix    string `json:"prefix"`
		UpdatedAt string `json:"updated_at"`
		Mode      string `json:"mode"`
	}
	if err := json.Unmarshal(postRec.Body.Bytes(), &legacyResp); err != nil {
		t.Fatal(err)
	}
	if !legacyResp.OK || legacyResp.Length != 1266 || legacyResp.Prefix != tok[:8] || legacyResp.UpdatedAt == "" || legacyResp.Mode != "push_global" {
		t.Fatalf("unexpected legacy POST resp: %+v", legacyResp)
	}
	diskRaw, err := os.ReadFile(fp)
	if err != nil || strings.TrimSpace(string(diskRaw)) != tok {
		t.Fatalf("legacy POST did not persist file: err=%v len=%d", err, len(diskRaw))
	}

	getReq := httptest.NewRequest(http.MethodGet, "/panel/api/device_token", nil)
	getReq.Header.Set("Authorization", "Bearer k")
	getRec := httptest.NewRecorder()
	p.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET code=%d body=%s", getRec.Code, getRec.Body.String())
	}
	if strings.Contains(getRec.Body.String(), tok) {
		t.Fatal("GET /panel/api/device_token leaked full token")
	}
	var st upstream.DeviceTokenStatus
	if err := json.Unmarshal(getRec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Mode != "push_global" || !st.Ready || st.TokenLen != 1266 || st.TokenPrefix != "v3:B…" {
		t.Fatalf("unexpected GET status: %+v", st)
	}

	req := httptest.NewRequest(http.MethodPost, "https://example.invalid/v2/chat/completions", nil)
	up.ChatHeaders(req, &auth.Auth{UID: "u1", AccessToken: "at"}, "", upstream.ChatMeta{})
	if got := req.Header.Get("X-Device-Token"); got != tok {
		t.Fatalf("ChatHeaders X-Device-Token len=%d want %d", len(got), len(tok))
	}
}
