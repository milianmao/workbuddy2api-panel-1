// refresh_headers_test.go 钉住 5.13.2 对齐后 refresh / chat 两条链新增的头。
//
// 三条断言各自对应一处「旧实现漏发、上游会当指纹看」的缺口：
//
//  1. refresh 的 X-Tenant-Id —— AuthenticationHttpInterceptor 对每条请求都注入
//     X-Enterprise-Id + X-Tenant-Id，refresh 一个 X-No-* 哨兵都不发，所以企业号
//     refresh 必须双发；旧实现只发前者。
//  2. refresh 的 X-Device-Token —— 设备令牌 provider 按 origin 覆盖，
//     /auth/token/refresh 在覆盖范围内（见 headers.go RefreshHeaders 第 3 点）。
//  3. chat 的 X-Agent-Core / X-Feature-Module —— prepareContext 尾部无条件写，
//     后者恒为空串但**照发**。空值头不能用 hdr.Get() 断言（缺失与空串同形），
//     必须查 Header map 的键是否存在。
package upstream

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
)

// TestRefreshHeadersEnterpriseTenant 企业号 refresh 同时发 X-Enterprise-Id 与
// X-Tenant-Id（同值）；个人号两个都不发——桌面端个人号不发 X-No-* 哨兵。
func TestRefreshHeadersEnterpriseTenant(t *testing.T) {
	c := New()

	req := httptest.NewRequest("POST", "https://www.workbuddy.cn/v2/plugin/auth/token/refresh", nil)
	c.RefreshHeaders(req, &auth.Auth{UID: "u1", AccessToken: "at", RefreshToken: "rt", EnterpriseID: "ent-1"})
	if got := req.Header.Get("X-Enterprise-Id"); got != "ent-1" {
		t.Errorf("X-Enterprise-Id=%q want ent-1", got)
	}
	if got := req.Header.Get("X-Tenant-Id"); got != "ent-1" {
		t.Errorf("X-Tenant-Id=%q want ent-1（拦截器注入，旧实现漏发）", got)
	}

	req = httptest.NewRequest("POST", "https://www.workbuddy.cn/v2/plugin/auth/token/refresh", nil)
	c.RefreshHeaders(req, &auth.Auth{UID: "u1", AccessToken: "at", RefreshToken: "rt"})
	for _, h := range []string{"X-Enterprise-Id", "X-Tenant-Id"} {
		if _, ok := req.Header[http.CanonicalHeaderKey(h)]; ok {
			t.Errorf("个人号 refresh 不应发 %s（真机无此头，也无 X-No-* 哨兵）", h)
		}
	}
}

// TestRefreshHeadersDeviceToken refresh 在设备令牌 provider 的 origin 覆盖范围内：
// 有 token 就发，没有就不发（真机此时发的是 X-Device-Token-Error，网关不伪造）。
func TestRefreshHeadersDeviceToken(t *testing.T) {
	c := New()

	req := httptest.NewRequest("POST", "https://www.workbuddy.cn/v2/plugin/auth/token/refresh", nil)
	c.RefreshHeaders(req, &auth.Auth{UID: "u1", AccessToken: "at", RefreshToken: "rt", DeviceToken: "tok"})
	if got := req.Header.Get("X-Device-Token"); got != "tok" {
		t.Errorf("X-Device-Token=%q want tok", got)
	}

	req = httptest.NewRequest("POST", "https://www.workbuddy.cn/v2/plugin/auth/token/refresh", nil)
	c.RefreshHeaders(req, &auth.Auth{UID: "u1", AccessToken: "at", RefreshToken: "rt"})
	if _, ok := req.Header["X-Device-Token"]; ok {
		t.Error("无设备令牌时不应发 X-Device-Token")
	}
}

// TestRefreshHeadersNoTraceHeaders refresh 不发链路头族：本机 5.13.2 tracing 关闭
// （EmptyTrace ⇒ EmptySpan.requestHeaders 返回 {}），5.9.4 真机夹具同样一条没有。
func TestRefreshHeadersNoTraceHeaders(t *testing.T) {
	c := New()
	req := httptest.NewRequest("POST", "https://www.workbuddy.cn/v2/plugin/auth/token/refresh", nil)
	c.RefreshHeaders(req, &auth.Auth{UID: "u1", AccessToken: "at", RefreshToken: "rt"})
	for _, h := range []string{
		"X-Trace-ID", "traceparent", "b3",
		"X-B3-TraceId", "X-B3-ParentSpanId", "X-B3-SpanId", "X-B3-Sampled",
	} {
		if _, ok := req.Header[http.CanonicalHeaderKey(h)]; ok {
			t.Errorf("refresh 不应发链路头 %s（tracing 关闭时官方为空）", h)
		}
	}
}

// TestChatHeadersAgentCoreAndFeatureModule chat 恒带 X-Agent-Core: agent-cli，
// X-Feature-Module 按场景分档：main 为 "local-task"，auxiliary 恒为空串但键仍上线。
func TestChatHeadersAgentCoreAndFeatureModule(t *testing.T) {
	c := New()

	req := httptest.NewRequest("POST", "https://www.workbuddy.cn/v2/chat/completions", nil)
	c.ChatHeaders(req, &auth.Auth{UID: "u1", AccessToken: "at"}, "", ChatMeta{})
	if got := req.Header.Get("X-Agent-Core"); got != "agent-cli" {
		t.Errorf("main X-Agent-Core=%q want agent-cli", got)
	}
	if got := req.Header.Get("X-Feature-Module"); got != "local-task" {
		t.Errorf("main X-Feature-Module=%q want local-task", got)
	}

	aux := httptest.NewRequest("POST", "https://www.workbuddy.cn/v2/chat/completions", nil)
	c.ChatHeaders(aux, &auth.Auth{UID: "u1", AccessToken: "at"}, "", ChatMeta{AgentType: AgentTypeAuxiliary})
	if got := aux.Header.Get("X-Agent-Core"); got != "agent-cli" {
		t.Errorf("aux X-Agent-Core=%q want agent-cli", got)
	}
	// 空值头：Get() 对「缺失」和「空串」同形，必须查键存在性。
	vals, ok := aux.Header["X-Feature-Module"]
	if !ok {
		t.Fatal("aux X-Feature-Module 缺失（官方 prepareContext 无条件写，空串也上线）")
	}
	if len(vals) != 1 || vals[0] != "" {
		t.Errorf("aux X-Feature-Module=%q want 单个空值", vals)
	}
}

// TestRefreshConnectionKeepAlive refresh 的 Connection: keep-alive 有真机原文
// （testdata/official_gl_refresh_head.txt 末两行），必须补发。
func TestRefreshConnectionKeepAlive(t *testing.T) {
	const p = "/v2/plugin/auth/token/refresh"
	if got := officialConnectionValue(p); got != "keep-alive" {
		t.Fatalf("officialConnectionValue(refresh)=%q want keep-alive", got)
	}
	req := httptest.NewRequest("POST", "https://www.workbuddy.cn"+p, nil)
	applyOfficialHead(req)
	if got := req.Header.Get("Connection"); got != "keep-alive" {
		t.Errorf("Connection=%q want keep-alive", got)
	}
}
