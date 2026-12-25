// presence.go 会话存在链（SessionPresenceService）的出站形态。
//
// 5.13.2 起桌面端多了一条链：登录后每台设备上报一次
// POST /v2/plugin/auth/sessions/report，之后按上游给的间隔打
// POST /v2/plugin/auth/sessions/heartbeat（app.asar main/connector-harness-marketplace.js）。
// 面板旧实现整条链不存在——上游看到的是一台「登录了却从不上线」的机器。
//
// 本文件只负责**线上形态**（base / 头 / 无 body / 响应语义），节奏与状态机在
// internal/presence。逐条依据：
//
//	端点      productManager.getEndpoint()（CN = https://www.workbuddy.cn）→ chatBase(a)
//	body      客户端 `post:(e,t)=>this.http.post(e,void 0,t)` —— **无 body**，
//	          Go 侧 nil body 的 POST 同样发出 `Content-Length: 0`、无 Content-Type
//	UA        AuthService._http 是 axios 实例 ⇒ `axios/1.16.1`（不是三段式 RPC UA）
//	头集      Accept / Accept-Encoding / Connection / Authorization / X-Domain /
//	          X-Client-* / X-Device-Token；**无** X-Product / X-Request-ID / X-User-Id /
//	          链路头族 / lane 头 —— 这条链不走 CommonHeaders，套上去就是多发一族
//	设备头     由调用方经 extra 传入，且只有 report 带（device-report provider 的
//	          路径白名单不含 heartbeat）。本包不自己取设备身份：指纹与头必须同源，
//	          交给调用方拿一份身份同时喂两边
//	超时      ps = 15000ms，由调用方的 ctx 实现，本包不叠第二层
//
// X-Device-Token 取不到时真机发的是 `X-Device-Token-Error: TURING_*`，本面板不发该头
// （issue #257 未决项，已知且被接受的偏差）——伪造一个错误码比缺一个头更显眼。
package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"strings"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
)

const (
	// PresenceReportPath 设备上报（每指纹一次）。
	PresenceReportPath = "/v2/plugin/auth/sessions/report"
	// PresenceHeartbeatPath 会话心跳（周期）。
	PresenceHeartbeatPath = "/v2/plugin/auth/sessions/heartbeat"

	// presenceUA 存在链的出站 UA：AuthService._http 是 axios 实例，恒发 axios 默认串。
	//
	// 不复用 billingUA：那条留了 client_name="SaaS" 的逃生开关（返回空串 → Go 默认
	// `Go-http-client/1.1`）。存在链没有这种开关——真机证据是明确的 axios 串，
	// 发 Go 默认 UA 等于自报非客户端。
	presenceUA = "axios/1.16.1"

	// presenceBodyLimit 响应体读取上限。存在链响应只有 {code,next_heartbeat_seconds} 量级，
	// 64 KiB 是纯防御值（防上游返回异常大页把内存吃掉）。
	presenceBodyLimit = 64 << 10
)

// PresenceResponse 一次存在链 POST 的结果。
//
// **不返回 error 表示「拿到了 HTTP 响应」**：非 2xx 也走这里（Status 带上），
// 因为客户端的判据是 `e.response?.status`（404/501 要走 30 分钟长退避），
// 而 doJSON 那套 *Error 会把 404 归成 ErrNotFound、5xx 归成 ErrServer —— 那是给
// 账号惩罚链路用的，存在链**绝不**碰池状态，所以这里只交原始 status。
type PresenceResponse struct {
	// Status HTTP 状态码；0 = 没拿到响应（传输层失败，见 err）。
	Status int
	// Body 解析后的 JSON 体（顶层对象）；空体 / 非 JSON / 非对象时为 nil。
	Body map[string]any
}

// OK 报告本次是否拿到了 2xx（客户端 axios 在非 2xx 时抛错，等价判据）。
func (r PresenceResponse) OK() bool { return r.Status >= 200 && r.Status < 300 }

// NextHeartbeatSeconds 对齐 readNextHeartbeatSeconds：
//
//	let n = t.next_heartbeat_seconds ?? t.data?.next_heartbeat_seconds
//	typeof n == 'number' && Number.isFinite(n) ? n : undefined
//
// 即顶层没有（或为 null）时再看 data 层；必须是有限数值，字符串/布尔一律不算。
// ok=false 表示上游没给（调用方回落默认间隔）。
func (r PresenceResponse) NextHeartbeatSeconds() (float64, bool) {
	if r.Body == nil {
		return 0, false
	}
	if v, ok := finiteNumber(r.Body["next_heartbeat_seconds"]); ok {
		return v, true
	}
	inner, ok := r.Body["data"].(map[string]any)
	if !ok {
		return 0, false
	}
	return finiteNumber(inner["next_heartbeat_seconds"])
}

// ReportAccepted 对齐 reportAccepted：`let t=e.code; return t===void 0||t===0`。
//
// 三条口径必须逐字对齐：①code 键**缺席** → 接受；②code 是数值 0 → 接受；
// ③code 为 null / 字符串 / 非零 → **不接受**（null 在 JS 里既不是 undefined 也不等于 0）。
// 空 body（Body == nil）等价于「整个对象不是 object」→ 客户端同样返回 true。
func (r PresenceResponse) ReportAccepted() bool {
	if r.Body == nil {
		return true
	}
	raw, present := r.Body["code"]
	if !present {
		return true
	}
	f, isNumber := raw.(float64)
	return isNumber && f == 0
}

// finiteNumber 把 JSON 数值收敛成 (float64, true)；非数值 / NaN / ±Inf 一律 false。
func finiteNumber(raw any) (float64, bool) {
	f, ok := raw.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// PresenceBase 存在链的 base（客户端 productManager.getEndpoint()）。
//
// 走 chatBase(a)：CN 账号落 ChatBaseCN（= www.workbuddy.cn，与 CN product.json 的
// endpoint 同值），global 账号落 global base —— 与该账号其余出站同域同出口。
// 去掉结尾斜杠（客户端 `.replace(/\/$/,”)`）。
func (c *Client) PresenceBase(a *auth.Auth) string {
	return strings.TrimRight(strings.TrimSpace(c.chatBase(a)), "/")
}

// PresenceHeaders 组装存在链的出站头。
//
// extra 是这条请求额外要带的头（report 传设备上报三头，heartbeat 传 nil）。
//
// Connection 必须显式写：officialConnectionValue 没有存在链条目（返回空串），
// 而 Go 认为 keep-alive 是默认值、从不自己发这一行；真机 axios 走 keepAlive agent，
// 线上是有的。Accept-Encoding 同理：显式声明会关掉 net/http 的透明解压，
// 响应体由 PresencePost 自己解（decodeResponseBody）。
func (c *Client) PresenceHeaders(req *http.Request, a *auth.Auth, extra map[string]string) {
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("User-Agent", presenceUA)
	req.Header.Set("Accept-Encoding", "gzip, compress, deflate, br")
	req.Header.Set("Connection", "keep-alive")
	if a != nil {
		if at := strings.TrimSpace(a.AccessTokenValue()); at != "" {
			req.Header.Set("Authorization", "Bearer "+at)
		}
		// X-Domain 只在 session.domain 非空时发（客户端 `...i?{"X-Domain":i}:{}`）。
		if d := strings.TrimSpace(a.DomainValue()); d != "" {
			req.Header.Set("X-Domain", d)
		}
	}
	// 客户端身份三头按 origin 注入，存在链同样在覆盖范围内。
	c.injectClientIdentityHeaders(req, a)
	c.injectDeviceToken(req, a)
	for k, v := range extra {
		req.Header.Set(k, v)
	}
}

// PresencePost 发一次无 body 的存在链 POST。
//
// 走 c.do(req, a, false)：与该账号其余出站同一条出口（代理池按 uid 选节点、
// 按凭据分连接池），也顺带走一遍头拼写归一。存在链的账号感知出站不能绕开这个收口——
// 「心跳从另一条出口发出去」比不发更糟。
//
// 返回 err 只表示**没拿到 HTTP 响应**（拨号/传输/读体/解压失败）；拿到了响应但状态码
// 不是 2xx 时 err 为 nil，由调用方看 Status。超时由调用方的 ctx 负责。
func (c *Client) PresencePost(ctx context.Context, a *auth.Auth, path string, extra map[string]string) (PresenceResponse, error) {
	var out PresenceResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.PresenceBase(a)+path, nil)
	if err != nil {
		return out, err
	}
	c.PresenceHeaders(req, a, extra)
	resp, err := c.do(req, a, false)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	out.Status = resp.StatusCode
	raw, err := io.ReadAll(io.LimitReader(resp.Body, presenceBodyLimit))
	if err != nil {
		return out, err
	}
	if raw, err = decodeResponseBody(resp, raw); err != nil {
		return out, err
	}
	if len(bytes.TrimSpace(raw)) > 0 {
		var body map[string]any
		if json.Unmarshal(raw, &body) == nil {
			out.Body = body
		}
	}
	return out, nil
}
