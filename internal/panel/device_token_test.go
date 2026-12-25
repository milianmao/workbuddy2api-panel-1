package panel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

func TestDeviceTokenAPI_AuthRequired(t *testing.T) {
	fp := filepath.Join(t.TempDir(), "device_token")
	up := &upstream.Client{DeviceTokenFile: fp}
	p := New(Config{APIKey: "secret-key", Upstream: up})

	for _, tc := range []struct {
		method string
		body   string
	}{
		{http.MethodGet, ""},
		{http.MethodPost, `{"device_token":"v3:abc"}`},
	} {
		req := httptest.NewRequest(tc.method, "/panel/api/device_token", strings.NewReader(tc.body))
		rec := httptest.NewRecorder()
		p.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s without key: code=%d want 401", tc.method, rec.Code)
		}
	}
}

func TestDeviceTokenAPI_Validation(t *testing.T) {
	// 未配置 device_token_file → POST 400
	pUnconfigured := New(Config{APIKey: "k", Upstream: &upstream.Client{}})
	req := httptest.NewRequest(http.MethodPost, "/panel/api/device_token", strings.NewReader(`{"device_token":"v3:abc"}`))
	req.Header.Set("Authorization", "Bearer k")
	rec := httptest.NewRecorder()
	pUnconfigured.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unconfigured POST code=%d want 400", rec.Code)
	}

	fp := filepath.Join(t.TempDir(), "device_token")
	p := New(Config{APIKey: "k", Upstream: &upstream.Client{DeviceTokenFile: fp}})

	badBodies := []struct {
		name string
		body string
	}{
		{"empty", `{"device_token":"   "}`},
		{"too_large", `{"device_token":"` + strings.Repeat("a", upstream.DeviceTokenFileMaxLen+1) + `"}`},
		{"crlf", `{"device_token":"v3:abc\r\nX-Evil: 1"}`},
		{"lf", `{"device_token":"v3:abc\ndef"}`},
		{"bad_json", `{not-json`},
	}
	for _, tc := range badBodies {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/panel/api/device_token", strings.NewReader(tc.body))
			r.Header.Set("Authorization", "Bearer k")
			w := httptest.NewRecorder()
			p.ServeHTTP(w, r)
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s: code=%d want 400 body=%s", tc.name, w.Code, w.Body.String())
			}
		})
	}
}

func TestDeviceTokenAPI_PushAndHotRead(t *testing.T) {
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

	getReq := httptest.NewRequest(http.MethodGet, "/panel/api/device_token", nil)
	getReq.Header.Set("Authorization", "Bearer k")
	getRec := httptest.NewRecorder()
	p.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET code=%d body=%s", getRec.Code, getRec.Body.String())
	}
	var st struct {
		Configured bool   `json:"configured"`
		Present    bool   `json:"present"`
		Length     int    `json:"length"`
		Prefix     string `json:"prefix"`
		UpdatedAt  string `json:"updated_at"`
		Error      string `json:"error"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &st); err != nil {
		t.Fatalf("unmarshal GET: %v", err)
	}
	if !st.Configured || !st.Present || st.Length != 1266 || st.Prefix != tok[:8] || st.UpdatedAt == "" || st.Error != "" {
		t.Fatalf("unexpected status: %+v", st)
	}
	if strings.Contains(getRec.Body.String(), tok) {
		t.Fatal("GET /panel/api/device_token leaked full token")
	}

	// 端到端验证：POST 原子落盘后，upstream.ChatHeaders 立刻热读并注入完整 1266B 令牌。
	req := httptest.NewRequest(http.MethodPost, "https://example.invalid/v2/chat/completions", nil)
	up.ChatHeaders(req, &auth.Auth{UID: "u1", AccessToken: "at"}, "", upstream.ChatMeta{})
	if got := req.Header.Get("X-Device-Token"); got != tok {
		t.Fatalf("ChatHeaders X-Device-Token len=%d want %d", len(got), len(tok))
	}
}
