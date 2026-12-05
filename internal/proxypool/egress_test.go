package proxypool

import "testing"

// TestEgressReady 选号前置判据：钉住的节点被判死 / 停用 / 已删时，这一单必然在
// 拨号前失败（selectLocked → no healthy proxy available，do=0ms），必须在选号阶段
// 就跳过这个号，而不是打过去再让客户端吃 503。
func TestEgressReady(t *testing.T) {
	m := testManager(t, "")
	okID := addProxy(t, m, "http://1.2.3.4:8080")
	deadID := addProxy(t, m, "http://5.6.7.8:8080")
	offID := addProxy(t, m, "http://9.9.9.9:8080")
	goneID := addProxy(t, m, "http://10.0.0.1:8080")

	m.mu.Lock()
	m.health[okID] = health{status: "healthy"}
	m.health[deadID] = health{status: "unhealthy"}
	for i := range m.data.Nodes {
		if m.data.Nodes[i].ID == offID {
			m.data.Nodes[i].Enabled = false
		}
	}
	m.mu.Unlock()

	for uid, b := range map[string]Binding{
		"ok":     {Mode: "fixed", ProxyID: okID},
		"dead":   {Mode: "fixed", ProxyID: deadID},
		"off":    {Mode: "fixed", ProxyID: offID},
		"gone":   {Mode: "fixed", ProxyID: goneID},
		"random": {Mode: "random"},
		"direct": {Mode: "direct"},
	} {
		if err := m.Bind(uid, b); err != nil {
			t.Fatalf("bind %s: %v", uid, err)
		}
	}
	// 节点被换订阅 / 手工改盘后删掉，绑定还留在盘上：请求必然失败，判定要看得出。
	m.mu.Lock()
	kept := m.data.Nodes[:0]
	for _, n := range m.data.Nodes {
		if n.ID != goneID {
			kept = append(kept, n)
		}
	}
	m.data.Nodes = kept
	m.mu.Unlock()

	cases := []struct {
		uid  string
		want bool
	}{
		{"ok", true},      // 钉在健康节点
		{"dead", false},   // 钉在被判死的节点
		{"off", false},    // 钉在停用的节点
		{"gone", false},   // 绑定的节点已不在池里
		{"random", true},  // 随机池：用哪个节点到请求时才定，账号层面无从预判
		{"direct", true},  // 显式直连
		{"unbound", true}, // 没有绑定且 realm 默认 direct
	}
	for _, c := range cases {
		if got := m.EgressReady(c.uid, "cn"); got != c.want {
			t.Fatalf("%s: EgressReady=%v，期望 %v", c.uid, got, c.want)
		}
	}

	// realm 默认出口是 fixed 时必须按该节点判定（未绑定的号也会走它）。
	if err := m.BindRealm("global", Binding{Mode: "fixed", ProxyID: deadID}); err != nil {
		t.Fatal(err)
	}
	if m.EgressReady("unbound", "global") {
		t.Fatal("global 默认出口被判死时，未绑定号的 global 请求必然失败，应返回 false")
	}
	if !m.EgressReady("unbound", "cn") {
		t.Fatal("cn 域默认 direct，不该被 global 的默认出口牵连")
	}
	// 已关闭的池不在这里制造「整池不可选」，留给请求路径自己报错。
	m.Close()
	if !m.EgressReady("dead", "cn") {
		t.Fatal("池关闭后 EgressReady 应返回 true")
	}
}
