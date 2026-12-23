package panel

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
)

// TestProxyAPIRegionSettingsAndValidation 上游 #428 口径：测活设置新增
// max_bindings_per_proxy / rebind_minutes 且越界 400；账号绑代理支持 mode=region。
// （上游测试文件 proxies_test.go 在本仓被 proxy.go 替代，该用例落在这里。）
func TestProxyAPIRegionSettingsAndValidation(t *testing.T) {
	m, err := proxypool.New(filepath.Join(t.TempDir(), "proxy-pool.json"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	p := New(Config{Pool: pool.New(""), ProxyPool: m, APIKey: "panel-key"})
	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/panel/api/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer panel-key")
		rec := httptest.NewRecorder()
		p.ServeHTTP(rec, req)
		return rec
	}
	base := `"url":"http://localhost:1/health","interval_seconds":60,"timeout_seconds":10,"failure_threshold":3,"success_threshold":2`
	rec := call("PUT", "proxies/health", `{`+base+`,"max_bindings_per_proxy":2,"rebind_minutes":30}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("save region settings: %d %s", rec.Code, rec.Body)
	}
	if s := m.Snapshot().Health; s.MaxBindingsPerProxy != 2 || s.RebindMinutes != 30 {
		t.Fatalf("region settings not saved: %+v", s)
	}
	for _, body := range []string{
		`{` + base + `,"max_bindings_per_proxy":1001}`,
		`{` + base + `,"rebind_minutes":-1}`,
	} {
		if rec := call("PUT", "proxies/health", body); rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid region settings should be 400: %d %s", rec.Code, rec.Body)
		}
	}
	p.cfg.Pool.Add(&auth.Auth{UID: "u1", AccessToken: "token"})
	for _, body := range []string{
		`{"mode":"region"}`,
		`{"mode":"region","region":"CN|广东"}`,
		`{"mode":"fixed","proxy_id":"missing","region":"CN|广东"}`,
	} {
		if rec := call("PUT", "accounts/u1/proxy", body); rec.Code != http.StatusBadRequest && rec.Code != http.StatusNotFound {
			t.Fatalf("invalid region binding should fail (%s): %d %s", body, rec.Code, rec.Body)
		}
	}
}
