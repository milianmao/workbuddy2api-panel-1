// presence_test.go 钉住存在链的线上形态与节奏判据。
//
// 每条用例对应 app.asar 里一处会改变线上行为的分支：设备头只挂 report、
// 标记命中不再上报、reportAccepted 的三态、clampIntervalMs 的夹取、
// 404/501 的 30 分钟长退避、stopUntilNextLogin 的「等重登」语义。
package upstream

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
)

func presenceClient(srv *httptest.Server) *Client {
	return &Client{HTTP: srv.Client(), ChatBaseCN: srv.URL}
}

func presenceAuth() *auth.Auth {
	return &auth.Auth{
		UID:         "11111111-2222-4333-8444-555555555555",
		AccessToken: "at-1",
		Domain:      "www.workbuddy.cn",
	}
}

// TestPresenceWireShape 存在链的线上头集合（真机 5.13.2 逐字段核对）。
func TestPresenceWireShape(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		io.WriteString(w, `{"code":0}`)
	}))
	defer srv.Close()

	c := presenceClient(srv)
	a := presenceAuth()
	if _, err := c.PresencePost(context.Background(), a, PresenceHeartbeatPath, nil); err != nil {
		t.Fatalf("PresencePost: %v", err)
	}
	if got == nil {
		t.Fatal("服务端没收到请求")
	}
	if got.Method != http.MethodPost {
		t.Errorf("method=%s want POST", got.Method)
	}
	if got.URL.Path != PresenceHeartbeatPath {
		t.Errorf("path=%s want %s", got.URL.Path, PresenceHeartbeatPath)
	}
	// 无 body：客户端 `post(url, void 0, cfg)`。
	if got.ContentLength != 0 {
		t.Errorf("ContentLength=%d want 0", got.ContentLength)
	}
	if h := got.Header.Get("Content-Type"); h != "" {
		t.Errorf("Content-Type=%q want 空（无 body 就不该有）", h)
	}
	want := map[string]string{
		"Accept":            "application/json, text/plain, */*",
		"Accept-Encoding":   "gzip, compress, deflate, br",
		"Connection":        "keep-alive",
		"Authorization":     "Bearer at-1",
		"X-Domain":          "www.workbuddy.cn",
		"User-Agent":        presenceUA,
		"X-Client-Version":  defaultClientVersionCN,
		"X-Client-Platform": defaultClientIdentityPlatform,
		"X-Client-Product":  defaultClientIdentityProduct,
	}
	for k, v := range want {
		if g := got.Header.Get(k); g != v {
			t.Errorf("%s=%q want %q", k, g, v)
		}
	}
	// CommonHeaders 会带上这两族，存在链不该有。
	for _, k := range []string{"X-Product", "X-Request-Id", "X-User-Id", "X-Trace-Id", "X-B3-TraceId", "X-B3-SpanId"} {
		if g := got.Header.Get(k); g != "" {
			t.Errorf("%s=%q want 空（存在链不发这一族）", k, g)
		}
	}
}

// TestPresenceExtraHeaders extra 原样落线，且只在该请求上出现。
func TestPresenceExtraHeaders(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		io.WriteString(w, `{"code":0}`)
	}))
	defer srv.Close()

	c := presenceClient(srv)
	extra := map[string]string{"X-Device-Id": "dev-1", "X-Channel-Device-Id": "dev-1", "X-Device-Name": "host"}
	if _, err := c.PresencePost(context.Background(), presenceAuth(), PresenceReportPath, extra); err != nil {
		t.Fatalf("PresencePost: %v", err)
	}
	for k, v := range extra {
		if g := got.Header.Get(k); g != v {
			t.Errorf("%s=%q want %q", k, g, v)
		}
	}
}

// TestPresenceNoDomainHeader session.domain 为空时不发 X-Domain（客户端 `...i?{...}:{}`）。
func TestPresenceNoDomainHeader(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		io.WriteString(w, `{"code":0}`)
	}))
	defer srv.Close()

	a := presenceAuth()
	a.Domain = ""
	if _, err := presenceClient(srv).PresencePost(context.Background(), a, PresenceHeartbeatPath, nil); err != nil {
		t.Fatalf("PresencePost: %v", err)
	}
	if _, ok := got.Header["X-Domain"]; ok {
		t.Error("domain 为空时不应出现 X-Domain")
	}
}

// TestPresenceBaseTrimsSlash 客户端 `.replace(/\/$/,”)`。
func TestPresenceBaseTrimsSlash(t *testing.T) {
	c := &Client{ChatBaseCN: "https://www.workbuddy.cn/"}
	if got := c.PresenceBase(presenceAuth()); got != "https://www.workbuddy.cn" {
		t.Errorf("PresenceBase=%q want https://www.workbuddy.cn", got)
	}
}

// TestPresenceNon2xxIsNotError 拿到响应就算成功——状态码交给调用方看，
// 因为 404/501 要走 30 分钟长退避，不能被 doJSON 那套 *Error 吞成 ErrNotFound。
func TestPresenceNon2xxIsNotError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"code":404}`)
	}))
	defer srv.Close()

	resp, err := presenceClient(srv).PresencePost(context.Background(), presenceAuth(), PresenceHeartbeatPath, nil)
	if err != nil {
		t.Fatalf("非 2xx 不该返回 err: %v", err)
	}
	if resp.Status != http.StatusNotFound {
		t.Errorf("Status=%d want 404", resp.Status)
	}
	if resp.OK() {
		t.Error("OK() 应为 false")
	}
}

// TestPresenceTransportError 拨号失败返回 err 且 Status 恒 0。
func TestPresenceTransportError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := srv.URL
	srv.Close() // 关掉后连接必失败

	// 手工构造的 Client（零值 httptest.Server 的 Client() 是 nil，会把 HTTP 打成 nil 指针）。
	c := &Client{HTTP: &http.Client{}, ChatBaseCN: url}
	resp, err := c.PresencePost(context.Background(), presenceAuth(), PresenceHeartbeatPath, nil)
	if err == nil {
		t.Fatal("服务端已关闭，应返回 err")
	}
	if resp.Status != 0 {
		t.Errorf("Status=%d want 0（没拿到响应）", resp.Status)
	}
}

// TestPresenceDecodesGzip 显式 Accept-Encoding 关掉了 net/http 的透明解压，
// 响应体必须由本包自己解——漏了这步所有存在链响应都解析失败。
func TestPresenceDecodesGzip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		_, _ = zw.Write([]byte(`{"next_heartbeat_seconds":42}`))
		_ = zw.Close()
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	resp, err := presenceClient(srv).PresencePost(context.Background(), presenceAuth(), PresenceHeartbeatPath, nil)
	if err != nil {
		t.Fatalf("PresencePost: %v", err)
	}
	if sec, ok := resp.NextHeartbeatSeconds(); !ok || sec != 42 {
		t.Errorf("NextHeartbeatSeconds=(%v,%v) want (42,true)", sec, ok)
	}
}

// TestNextHeartbeatSeconds 对齐 readNextHeartbeatSeconds 的取值链。
func TestNextHeartbeatSeconds(t *testing.T) {
	cases := []struct {
		name string
		body map[string]any
		want float64
		ok   bool
	}{
		{"顶层", map[string]any{"next_heartbeat_seconds": float64(60)}, 60, true},
		{"顶层缺席回落 data", map[string]any{"data": map[string]any{"next_heartbeat_seconds": float64(120)}}, 120, true},
		{"顶层 null 回落 data", map[string]any{"next_heartbeat_seconds": nil, "data": map[string]any{"next_heartbeat_seconds": float64(45)}}, 45, true},
		{"顶层优先于 data", map[string]any{"next_heartbeat_seconds": float64(10), "data": map[string]any{"next_heartbeat_seconds": float64(99)}}, 10, true},
		{"字符串不算数", map[string]any{"next_heartbeat_seconds": "60"}, 0, false},
		{"布尔不算数", map[string]any{"next_heartbeat_seconds": true}, 0, false},
		{"没有这个键", map[string]any{"code": float64(0)}, 0, false},
		{"data 不是对象", map[string]any{"data": "x"}, 0, false},
		{"空 body", nil, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sec, ok := PresenceResponse{Body: c.body}.NextHeartbeatSeconds()
			if ok != c.ok || sec != c.want {
				t.Errorf("got (%v,%v) want (%v,%v)", sec, ok, c.want, c.ok)
			}
		})
	}
}

// TestReportAccepted 对齐 reportAccepted：`t===void 0 || t===0`。
func TestReportAccepted(t *testing.T) {
	cases := []struct {
		name string
		body map[string]any
		want bool
	}{
		{"code 缺席", map[string]any{"data": map[string]any{}}, true},
		{"code 为 0", map[string]any{"code": float64(0)}, true},
		{"code 非零", map[string]any{"code": float64(1)}, false},
		{"code 为 null", map[string]any{"code": nil}, false},
		{"code 为字符串", map[string]any{"code": "0"}, false},
		{"code 为布尔", map[string]any{"code": false}, false},
		{"空 body", nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := (PresenceResponse{Body: c.body}).ReportAccepted(); got != c.want {
				t.Errorf("ReportAccepted()=%v want %v", got, c.want)
			}
		})
	}
}

// TestPresenceEmptyBody 上游回空体（非 JSON）时不算错，Body 留 nil。
func TestPresenceEmptyBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	resp, err := presenceClient(srv).PresencePost(context.Background(), presenceAuth(), PresenceHeartbeatPath, nil)
	if err != nil {
		t.Fatalf("PresencePost: %v", err)
	}
	if resp.Body != nil {
		t.Errorf("Body=%v want nil", resp.Body)
	}
	if !resp.ReportAccepted() {
		t.Error("空 body 的 reportAccepted 应为 true（客户端同款）")
	}
}

// TestPresenceBodyLimit 响应体读取有上限，上游回大页不会把内存吃掉。
func TestPresenceBodyLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"pad":"`))
		chunk := strings.Repeat("a", 4096)
		for written := 0; written < presenceBodyLimit*2; written += len(chunk) {
			_, _ = w.Write([]byte(chunk))
		}
		_, _ = w.Write([]byte(`"}`))
	}))
	defer srv.Close()

	resp, err := presenceClient(srv).PresencePost(context.Background(), presenceAuth(), PresenceHeartbeatPath, nil)
	if err != nil {
		t.Fatalf("PresencePost: %v", err)
	}
	// 被截断的 body 不是合法 JSON → Body 留 nil，而不是 panic 或吃满内存。
	if resp.Body != nil {
		t.Errorf("超限 body 应解析失败留 nil，实际 %v", resp.Body)
	}
}
