package panel

import (
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
)

// TestAccountProxyViewsState 账号行「代理」格的上色数据源必须与 /panel/api/proxies
// 的 status 同口径：停用优先 → 探测结论 → 没测过算 pending；绑定指向已删节点算 missing。
//
// 用户 2026-12-08 的要求是「红色代表不行，绿色代表可用」，而 proxy_ok 只表示
// 「节点存在且启用」，不反映探测结论——所以 overview 必须多带一个 proxy_state，
// 否则探测判死的节点在账号行里照样显示绿色。
func TestAccountProxyViewsState(t *testing.T) {
	snap := proxypool.Snapshot{
		Proxies: []proxypool.View{
			{ID: "h", Name: "n-h", Enabled: true, Status: "healthy", LatencyMS: 128},
			{ID: "u", Name: "n-u", Enabled: true, Status: "unhealthy", LastError: "dial tcp 1.2.3.4:443: i/o timeout"},
			{ID: "p", Name: "n-p", Enabled: true},                     // Status 空 = 从没测过
			{ID: "d", Name: "n-d", Enabled: false, Status: "healthy"}, // 停用优先，别再报 healthy
		},
		Bindings: map[string]proxypool.Binding{
			"a-h": {Mode: "fixed", ProxyID: "h"},
			"a-u": {Mode: "fixed", ProxyID: "u"},
			"a-p": {Mode: "fixed", ProxyID: "p"},
			"a-d": {Mode: "fixed", ProxyID: "d"},
			"a-x": {Mode: "fixed", ProxyID: "gone"},
			"a-r": {Mode: "direct"},
		},
	}
	views := (&Panel{}).accountProxyViews(snap)

	for _, c := range []struct{ uid, want string }{
		{"a-h", "healthy"},
		{"a-u", "unhealthy"},
		{"a-p", "pending"},
		{"a-d", "disabled"},
		{"a-x", "missing"},
		{"a-r", "direct"},
	} {
		if got := views[c.uid].ProxyState; got != c.want {
			t.Errorf("%s: proxy_state = %q, want %q", c.uid, got, c.want)
		}
	}

	if v := views["a-h"]; v.ProxyLatency != 128 || v.ProxyError != "" {
		t.Errorf("健康节点应带延迟、不带错误，得到 %+v", v)
	}
	if v := views["a-u"]; v.ProxyError == "" {
		t.Errorf("判死节点必须带最近错误（hover 说明「为什么红」），得到 %+v", v)
	}
	if v := views["a-d"]; v.ProxyOK {
		t.Errorf("停用节点的 proxy_ok 必须仍是 false（老字段语义不能改）")
	}
	if v := views["a-x"]; !strings.Contains(v.ProxyTag, "节点已删除") {
		t.Errorf("绑定指向已删节点时应显示「节点已删除」，得到 %q", v.ProxyTag)
	}

	// 错误串要截断：节点报错可能带整段 TLS/HTTP 状态行，overview 不该整段扛出去。
	long := proxypool.Snapshot{
		Proxies:  []proxypool.View{{ID: "L", Name: "n-L", Enabled: true, Status: "unhealthy", LastError: strings.Repeat("x", 400)}},
		Bindings: map[string]proxypool.Binding{"a": {Mode: "fixed", ProxyID: "L"}},
	}
	if n := len([]rune((&Panel{}).accountProxyViews(long)["a"].ProxyError)); n > 121 {
		t.Errorf("错误串应截断到 120 字内，得到 %d 字", n)
	}
}
