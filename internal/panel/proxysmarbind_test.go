package panel

import (
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
)

// TestPlanSmartBind 策略钉死：只搬「存活号 + 代理已失效」，目标只挑健康且有空位的节点，
// 每节点 ≤2 / 每出口 IP ≤2，出口 IP 优先摊开，延迟 ≤1300ms；没空位记 skipped。
func TestPlanSmartBind(t *testing.T) {
	views := []proxypool.View{
		{ID: "bad", Enabled: true, Status: "unhealthy", Failures: 5, LastError: "health check timed out",
			Exit: proxypool.ExitInfo{IP: "9.9.9.9"}, BoundCount: 1},
		{ID: "badslow", Enabled: true, Status: "healthy", Failures: 3,
			Exit: proxypool.ExitInfo{IP: "8.8.8.8"}, BoundCount: 1},
		{ID: "good1", Enabled: true, Status: "healthy", LatencyMS: 200,
			Exit: proxypool.ExitInfo{IP: "1.1.1.1"}, BoundCount: 1},
		{ID: "good2", Enabled: true, Status: "healthy", LatencyMS: 500,
			Exit: proxypool.ExitInfo{IP: "2.2.2.2"}},
		{ID: "good3", Enabled: true, Status: "healthy", LatencyMS: 100,
			Exit: proxypool.ExitInfo{IP: "2.2.2.2"}},
		{ID: "okbound", Enabled: true, Status: "healthy", LatencyMS: 400,
			Exit: proxypool.ExitInfo{IP: "0.0.0.0"}, BoundCount: 1},
		{ID: "slow", Enabled: true, Status: "healthy", LatencyMS: 2000,
			Exit: proxypool.ExitInfo{IP: "3.3.3.3"}},
		{ID: "pending", Enabled: true, Status: "pending", LatencyMS: 50,
			Exit: proxypool.ExitInfo{IP: "4.4.4.4"}},
		{ID: "failing", Enabled: true, Status: "healthy", Failures: 1, LatencyMS: 50,
			Exit: proxypool.ExitInfo{IP: "5.5.5.5"}},
		{ID: "noip", Enabled: true, Status: "healthy", LatencyMS: 50},
		{ID: "info", Enabled: true, Status: "healthy", LatencyMS: 10, Name: "剩余流量：1.89 TB",
			Exit: proxypool.ExitInfo{IP: "6.6.6.6"}},
		{ID: "full", Enabled: true, Status: "healthy", LatencyMS: 50,
			Exit: proxypool.ExitInfo{IP: "7.7.7.7"}, BoundCount: 2},
		{ID: "sharetwo", Enabled: true, Status: "healthy", LatencyMS: 50,
			Exit: proxypool.ExitInfo{IP: "7.7.7.7"}},
	}
	bindings := map[string]proxypool.Binding{
		"u1": {Mode: "fixed", ProxyID: "bad"},
		"u2": {Mode: "fixed", ProxyID: "badslow"},
		"u3": {Mode: "fixed", ProxyID: "gone"},
		"u4": {Mode: "fixed", ProxyID: "okbound"}, // 绑定还好着，不动
		"u6": {Mode: "fixed", ProxyID: "bad"},
		"u7": {Mode: "fixed", ProxyID: "bad"},
		"u8": {Mode: "fixed", ProxyID: "bad"},
		"u9": {Mode: "random"}, // 不是固定绑定，不碰
	}
	accounts := []smartBindAccount{
		{UID: "u1"}, {UID: "u2"}, {UID: "u3"}, {UID: "u4"},
		{UID: "u6"}, {UID: "u7"}, {UID: "u8"}, {UID: "u9"},
	}

	moves, skipped := planSmartBind(views, bindings, accounts, nil)
	if len(moves) != 4 {
		t.Fatalf("应能换 4 个（空位：good1/good2/good3/okbound 的 4 个位），实际 %d：%+v", len(moves), moves)
	}
	if len(skipped) != 2 {
		t.Fatalf("空位用完后的 u7/u8 应记 2 个 skipped，实际 %d：%+v", len(skipped), skipped)
	}
	wantTo := []string{"good3", "good2", "good1", "okbound"}
	for i, mv := range moves {
		if mv.ToNodeID != wantTo[i] {
			t.Fatalf("第 %d 个目标应是 %s（出口 IP 摊开 → 节点空位 → 延迟），实际 %s", i+1, wantTo[i], mv.ToNodeID)
		}
		if mv.ExitIP == "" || mv.LatencyMS <= 0 {
			t.Fatalf("第 %d 个缺出口 IP / 延迟：%+v", i+1, mv)
		}
		if mv.FromState == "" || mv.FromNode == "" {
			t.Fatalf("第 %d 个缺旧节点 / 原因：%+v", i+1, mv)
		}
	}
	if moves[2].FromNode != "（已删除的节点）" {
		t.Fatalf("u3 的旧节点已删，标签应是占位文案，实际 %q", moves[2].FromNode)
	}
	// 目标节点 / 出口 IP 计数逐个自证不超发。
	seen := map[string]int{}
	for _, mv := range moves {
		seen[mv.ToNodeID] = mv.NodeCount
	}
	if seen["good1"] != 2 {
		t.Fatalf("good1 最终应 2 个绑定（u3 搬入后占满），实际 %d", seen["good1"])
	}
	if moves[3].IPCount != 2 {
		t.Fatalf("okbound 搬完同出口 IP 应正好 2 个，实际 %d", moves[3].IPCount)
	}
	for _, mv := range moves {
		if mv.UID == "u4" {
			t.Fatalf("健康绑定 u4 不该被换：%+v", mv)
		}
	}
	for _, sk := range skipped {
		if sk.Reason == "" {
			t.Fatalf("skipped 必须带原因：%+v", sk)
		}
	}
}

// TestPlanSmartBindNoSlot 没有健康节点空位时：不搬，记 skipped 并说明原因。
func TestPlanSmartBindNoSlot(t *testing.T) {
	views := []proxypool.View{
		{ID: "bad", Enabled: true, Status: "unhealthy", Exit: proxypool.ExitInfo{IP: "9.9.9.9"}, BoundCount: 1},
		{ID: "ok", Enabled: true, Status: "healthy", LatencyMS: 100, Exit: proxypool.ExitInfo{IP: "1.1.1.1"}, BoundCount: 2},
	}
	bindings := map[string]proxypool.Binding{"u1": {Mode: "fixed", ProxyID: "bad"}}
	moves, skipped := planSmartBind(views, bindings, []smartBindAccount{{UID: "u1"}}, nil)
	if len(moves) != 0 || len(skipped) != 1 {
		t.Fatalf("没有空位应 moves=0 skipped=1，实际 %d / %d", len(moves), len(skipped))
	}
}

// TestSmartBindAPI 接口装配：u1 绑在「还没探测过（pending）」的节点上 → 视为代理不可用，
// 但没有健康节点可去 → skipped=1、moved=0，响应里 reason 说明。
func TestSmartBindAPI(t *testing.T) {
	f := newProxyFixture(t)
	nid := f.nodeID(t, "node-one")
	rec, _ := doJSONReq(t, f.pn, "POST", "/panel/api/accounts/u1/bind_proxy",
		map[string]any{"proxy_id": nid, "mode": "fixed"})
	if rec.Code != 200 {
		t.Fatalf("前置 bind_proxy 失败: %d %s", rec.Code, rec.Body.String())
	}
	rec, out := doJSONReq(t, f.pn, "POST", "/panel/api/proxies/smart_bind", nil)
	if rec.Code != 200 {
		t.Fatalf("smart_bind 应 200，得到 %d %s", rec.Code, rec.Body.String())
	}
	if out["ok"] != true {
		t.Fatalf("响应缺 ok:true: %v", out)
	}
	if got := out["checked"].(float64); got != 2 {
		t.Fatalf("checked 应为存活号数 2，实际 %v", got)
	}
	if got := out["moved_count"].(float64); got != 0 {
		t.Fatalf("两个节点都没探测过，不该搬成，实际 moved_count=%v", got)
	}
	if got := out["skipped_count"].(float64); got != 1 {
		t.Fatalf("u1 应记 1 个 skipped，实际 %v", got)
	}
	if _, has := out["reason"]; !has {
		t.Fatalf("一个都没搬成时必须带 reason: %v", out)
	}
	// 确认没有动手：u1 还绑在 node-one。
	snap := f.pp.Snapshot()
	if b := snap.Bindings["u1"]; b.Mode != "fixed" || b.ProxyID != nid {
		t.Fatalf("u1 的绑定不该被改：%+v", b)
	}
}

// TestSmartBindNoProxypool 没接代理池 → 501，不 panic。
func TestSmartBindNoProxypool(t *testing.T) {
	pn := New(Config{Version: "test"})
	rec, _ := doJSONReq(t, pn, "POST", "/panel/api/proxies/smart_bind", nil)
	if rec.Code != 501 {
		t.Fatalf("没接代理池应 501，得到 %d", rec.Code)
	}
}

// TestProxyUISmartBindButton 前端回归：代理池页按钮存在 → 点它发 POST /proxies/smart_bind，
// 并按 moved_count / skipped_count 汇总 toast。
func TestProxyUISmartBindButton(t *testing.T) {
	proxyUIRunNode(t, proxyUIHarness+`
(async () => {
  assert.ok(html.includes('id="btnProxySmartBind"'), 'index.html 缺少 #btnProxySmartBind');
  await ctx.loadProxies(true);
  calls.length = 0;
  await els['btnProxySmartBind'].onclick();
  const c = calls.find(x => x.url && x.url.includes('/panel/api/proxies/smart_bind'));
  assert.ok(c, '应调用 POST /panel/api/proxies/smart_bind: ' + JSON.stringify(calls));
  assert.strictEqual(c.method, 'POST');
  assert.ok(calls.some(x => x.toast && x.toast.includes('已换绑 2')), '应 toast 汇总: ' + JSON.stringify(calls));
  console.log('smart bind button passed');
})().catch(e => { console.error('FAIL:', e && e.message); process.exit(1); });
`)
}
