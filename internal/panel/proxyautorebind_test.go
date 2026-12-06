package panel

import (
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
)

// TestPlanAutoRebind 策略钉死：只搬「活号 + 死节点」，目标按空位/出口 IP/延迟筛，
// 每轮有额度，冷却中的号不动。
func TestPlanAutoRebind(t *testing.T) {
	views := []proxypool.View{
		{ID: "dead", Enabled: true, Status: "unhealthy", LastError: "health check timed out",
			Exit: proxypool.ExitInfo{IP: "1.1.1.1"}, BoundCount: 2},
		{ID: "off", Enabled: false, Status: "healthy", Exit: proxypool.ExitInfo{IP: "2.2.2.2"}},
		{ID: "full", Enabled: true, Status: "healthy", Exit: proxypool.ExitInfo{IP: "3.3.3.3"}, BoundCount: 5},
		{ID: "sameip", Enabled: true, Status: "healthy", Exit: proxypool.ExitInfo{IP: "1.1.1.1"}},
		{ID: "good", Enabled: true, Status: "healthy", Exit: proxypool.ExitInfo{IP: "4.4.4.4"}, LatencyMS: 300},
		{ID: "slow", Enabled: true, Status: "healthy", Exit: proxypool.ExitInfo{IP: "5.5.5.5"}, LatencyMS: 5000},
	}
	bindings := map[string]proxypool.Binding{
		"u1": {Mode: "fixed", ProxyID: "dead"},
		"u2": {Mode: "fixed", ProxyID: "dead"},
		"u3": {Mode: "fixed", ProxyID: "gone"}, // 节点已从池里删掉
		"u4": {Mode: "fixed", ProxyID: "dead"}, // 冷却中
		"u5": {Mode: "fixed", ProxyID: "dead"}, // 已禁用
		"u6": {Mode: "random"},                 // 不是固定绑定，不碰
	}
	s := proxyRebindSettings{
		enabled: true, cap: 5, interval: time.Minute,
		latencyMS: 1300, maxPerRound: 3, cooldown: 15 * time.Minute,
	}
	cooled := func(uid string) bool { return uid == "u4" }
	live := func(uid string) bool { return uid != "u5" }

	moves, skipped := planAutoRebind(views, bindings, s, cooled, live, nil)
	if len(moves) != 3 {
		t.Fatalf("应搬 3 个（u1/u2/u3），实际 %d：%+v", len(moves), moves)
	}
	if skipped != 1 {
		t.Fatalf("冷却中的 u4 应记 1 个 skipped，实际 %d", skipped)
	}
	for i, mv := range moves {
		if mv.ToID != "good" {
			t.Fatalf("第 %d 个目标应是 good（换 IP + 最低延迟），实际 %s", i+1, mv.ToID)
		}
		if mv.ToCount != i+1 {
			t.Fatalf("目标节点计数应逐个递增：第 %d 个得到 %d", i+1, mv.ToCount)
		}
	}
	if moves[2].FromLabel != "（已删除的节点）" {
		t.Fatalf("u3 的旧节点已删，标签应是占位文案，实际 %q", moves[2].FromLabel)
	}
	if moves[0].Why == "" {
		t.Fatal("换绑原因不该为空")
	}

	// 每轮额度：只给 1 个 → 另外两个记 skipped。
	s.maxPerRound = 1
	moves, skipped = planAutoRebind(views, bindings, s, cooled, live, nil)
	if len(moves) != 1 || skipped != 3 {
		t.Fatalf("每轮额度 1 时：moves=%d skipped=%d（期望 1 / 3）", len(moves), skipped)
	}

	// 没有空位：good 与 sameip 都占满（slow 早被延迟线挡掉）→ 一个都搬不动，
	// 全部记 skipped（3 个受害者 + 冷却中的 u4）。
	views[3].BoundCount = 5
	views[4].BoundCount = 5
	moves, skipped = planAutoRebind(views, bindings, s, cooled, live, nil)
	if len(moves) != 0 || skipped != 4 {
		t.Fatalf("没有空位时应 0 搬 / 4 跳过，实际 %d / %d", len(moves), skipped)
	}
}

// TestPickRebindCandidatePrefersOtherIP 换绑的第一目的是换 IP：有别的出口就优先换到别的，
// 只有同 IP 可选时才退一步（至少把号从死节点上救回来）；旧节点永不选。
func TestPickRebindCandidatePrefersOtherIP(t *testing.T) {
	same := &importBindCandidate{id: "same", ip: "1.1.1.1"}
	other := &importBindCandidate{id: "other", ip: "2.2.2.2"}
	cands := []*importBindCandidate{same, other}

	if got := pickRebindCandidate(cands, 5, "dead", "1.1.1.1", true); got == nil || got.id != "other" {
		t.Fatalf("应优先换到不同出口 IP 的节点，实际 %+v", got)
	}
	if got := pickRebindCandidate(cands, 5, "dead", "1.1.1.1", false); got == nil || got.id != "same" {
		t.Fatalf("退一步时按排序取第一个，实际 %+v", got)
	}
	if got := pickRebindCandidate(cands[:1], 5, "dead", "1.1.1.1", true); got != nil {
		t.Fatal("只剩同 IP 候选时，要求换 IP 的这轮应返回 nil")
	}
	if got := pickRebindCandidate(cands[:1], 5, "dead", "1.1.1.1", false); got == nil {
		t.Fatal("退一步应能选中同 IP 节点")
	}
	if got := pickRebindCandidate(cands, 5, "same", "1.1.1.1", false); got == nil || got.id != "other" {
		t.Fatalf("旧节点本身永不作为目标，实际 %+v", got)
	}
	full := []*importBindCandidate{{id: "full", ip: "3.3.3.3", count: 1}}
	if got := pickRebindCandidate(full, 1, "dead", "", false); got != nil {
		t.Fatal("满额节点不该被选中")
	}
	if got := pickRebindCandidate(full, 2, "dead", "", false); got == nil {
		t.Fatal("上限放宽到 2 时应可选中（count=1 < cap=2）")
	}
}

// TestAutoRebindOnceMovesDisabledNodeAccount 端到端：节点被停用 → 绑在它上面的号被搬到
// 另一个节点并落盘；紧接着再搬一次会被冷却挡住（不来回横跳）。
func TestAutoRebindOnceMovesDisabledNodeAccount(t *testing.T) {
	f := newProxyFixture(t)
	// 节点展示名来自桥里的 tag（Import 出来的 name 是 127.0.0.1:<port>，不能用它匹配）。
	n1 := f.nodeID(t, "node-one")
	n2 := f.nodeID(t, "node-two")
	off := false
	if err := f.pp.Update(n1, proxypool.Input{Enabled: &off}); err != nil {
		t.Fatal(err)
	}
	if err := f.pp.Bind("u1", proxypool.Binding{Mode: "fixed", ProxyID: n1}); err != nil {
		t.Fatal(err)
	}

	moved, _ := f.pn.AutoRebindNow()
	if moved != 1 {
		t.Fatalf("应搬 1 个，实际 %d", moved)
	}
	if got := f.pp.Snapshot().Bindings["u1"]; got.ProxyID != n2 {
		t.Fatalf("u1 应搬到 node-two(%s)，实际 %s", n2, got.ProxyID)
	}

	// 人为搬回死节点：冷却期内不该再搬（防振荡）。
	if err := f.pp.Bind("u1", proxypool.Binding{Mode: "fixed", ProxyID: n1}); err != nil {
		t.Fatal(err)
	}
	if moved, skipped := f.pn.AutoRebindNow(); moved != 0 || skipped != 1 {
		t.Fatalf("冷却期内应 0 搬 / 1 跳过，实际 %d / %d", moved, skipped)
	}
}
