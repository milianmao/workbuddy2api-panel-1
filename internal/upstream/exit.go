// exit.go 出站报文形态的最后一公里（我们的统一出口）。
//
// 上游把「头名拼写对齐（headcase.go）」和「补回官方必发的 Connection 头」挂在
// internal/upstream/proxy.go 的 do() 里——那是上游代理池带来的单一出站收口。
// 本 fork 的 do() 就在这里（上游那份 proxy.go 我们不收，等价实现放 exit.go），
// 语义逐字对齐：先按账号取 client，再按凭据分池，然后纠头名拼写、补 Connection，
// 最后交 #122 代理池按 uid 选节点。sendAligned 是给绕过 do() 的零星调用点用的
// 同一个收口（语义一致：先纠拼写，再补 Connection，最后才发）。
package upstream

import (
	"net/http"
	"strings"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
)

// officialConnectionValue 给出该 path 上官方客户端实际发送的 Connection 值。
//
// 2026-10-30 双版本真机抓包（CN 5.9.3 / GL 5.9.4）及 2026-12-25 双版本抓包
// （CN 5.13.2 / GL 5.13.4）：凡 HTTP/1.1 发出的请求（node fetch / axios）都显式
// 写了 Connection —— 除 /v3/config 是 close 外，其余全是 keep-alive；HTTP/2 的那些
// （/v1/metrics、playbook 等）没有这一行。
//
// 没抓到过的 path 返回空串，保持 Go 默认行为，不臆造。
func officialConnectionValue(path string) string {
	switch path {
	case "/v3/config":
		return "close"
	case "/v2/chat/completions", "/v2/chat/busy", "/v2/report",
		"/v2/plugin/auth/token/refresh",
		"/billing/meter/get-user-resource-summary",
		"/billing/meter/get-user-resource-paid-packages",
		"/billing/meter/get-user-resource-free-packages",
		"/v2/billing/meter/checkin-activity-status",
		"/portal/operation-platform/market/expert/list":
		return "keep-alive"
	}
	// 会话列表走同一条 node fetch 通道，抓包里全为 keep-alive。
	if strings.HasPrefix(path, "/console/as/conversations/") {
		return "keep-alive"
	}
	return ""
}

// applyConnectionHeader 把官方那个显式的 Connection 头补回去。
//
// close 不能写进 Header：net/http 的 transferWriter 会按 req.Close 自己写一行
// Connection: close，手写会重复成两行。keep-alive 相反 —— Go 认为它是默认值所以
// 从不发出，必须手写才会出现在线上字节里。
func applyConnectionHeader(req *http.Request) {
	switch officialConnectionValue(req.URL.Path) {
	case "close":
		req.Close = true
	case "keep-alive":
		req.Header.Set("Connection", "keep-alive")
	}
}

// applyOfficialHead 把一个请求的头改成官方线上形态（拼写 + Connection）。
// normalizeHeaderSpelling 会 Clone 一份，故调用方原 req 不被修改。
func applyOfficialHead(req *http.Request) *http.Request {
	req = normalizeHeaderSpelling(req)
	applyConnectionHeader(req)
	return req
}

// sendAligned 是本包唯一的「发出去」入口：先补头形态再发。
// 新增出站点请一律走这里，别直接 client.Do(req) —— 直接发就漏掉头形态对齐。
func sendAligned(client *http.Client, req *http.Request) (*http.Response, error) {
	return client.Do(applyOfficialHead(req))
}

// do 是「单一出站口」：上游自带的测试与探针都按 do(req, a, chat) 调用，
// 实现是本 fork 那套——按账号取 client（clientPairFor），再按凭据分池
// （connpool，上游 #324），最后交代理池选节点。
// 出口顺序固定：先按路径补头形态（拼写 + Connection），再交 #122 代理池按 uid
// 选节点。池子未装配（ProxyPool == nil）或 a 为空时退回原直连底座——与上游
// do() 的分支一致，保证未启用代理池时行为零变化。
func (c *Client) do(req *http.Request, a *auth.Auth, chat bool) (*http.Response, error) {
	regular, chatClient := c.clientPairFor(a)
	client := regular
	if chat {
		client = chatClient
	}
	// 按凭据再分一层连接池（上游 #324）：同一上游主机下两个账号绝不共用一条 TCP/TLS，
	// 否则一条连接上会先后出现两个 Authorization（见 connpool.go）。
	// 只对「共享底座」生效：注入了账号级 transport 时，它本身已按出口隔离，再套一层
	// 基座克隆反而会把它顶掉（connpool 的派生池是基座 Clone，不继承账号级拨号闭包）。
	// 经代理的账号另有一层隔离：下面 ProxyPool.Do 按 (节点, 凭据) 分池。
	if c.accountTransport == nil {
		client = c.clientFor(client, a)
	}
	prepared := applyOfficialHead(req)
	if c.ProxyPool == nil || a == nil {
		return client.Do(prepared)
	}
	// 代理池同样要按凭据分池：同一节点上两个账号共用一条 TCP 也是身份泄漏。
	return c.ProxyPool.Do(client, prepared, a.UID, a.Realm(), credKey(a))
}
