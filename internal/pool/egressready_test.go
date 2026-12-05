package pool

import (
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
)

// TestEgressDeadAccountNotPicked 出口被判死的号（号健康、但它钉住的代理节点挂了）
// 不能再被选中：选它这一单必然在拨号前失败（proxy route: no healthy proxy
// available，do=0ms），会把一次节点故障放大成一片 503；会话粘性还要能放得开。
func TestEgressDeadAccountNotPicked(t *testing.T) {
	withNoPickGap(t)
	p := New("")
	for _, uid := range []string{"dead-egress", "ok"} {
		p.Add(&auth.Auth{UID: uid})
	}
	p.SetCredits("dead-egress", 500, 500)
	p.SetCredits("ok", 500, 500)
	p.SetEgressReady(func(uid, realm string) bool { return uid != "dead-egress" })

	for i := 0; i < 30; i++ {
		a := p.Pick()
		if a == nil {
			t.Fatal("还有可用号，不该选不到")
		}
		if a.UID == "dead-egress" {
			t.Fatal("出口被判死的号仍被普通选号选中")
		}
	}
	// 粘性命中同样要挡住：PickByUID 返回 nil 是 handler 侧降级换号的触发条件。
	if a := p.PickByUID("dead-egress"); a != nil {
		t.Fatal("PickByUID 对出口判死的号应返回 nil（否则会话会被钉死在这个号上）")
	}
	if a := p.PickByUID("ok"); a == nil {
		t.Fatal("正常号应仍可直取（粘性）")
	}
	// 503 文案的成因拆解里要单列出来，否则「节点挂了」会被读成「号全挂了」。
	if n := p.NoPickForRealm("", "", nil); n.Egress != 1 || n.Healthy != 1 {
		t.Fatalf("拆解不符: %+v", n)
	}
	// 探活口径不受牵连：这是出口问题，账号级仍健康。
	if !p.ServableNow() {
		t.Fatal("ServableNow 不该被出口判死拉低")
	}
	// 钩子为 nil（未装配代理池 / 测试）时必须零行为变化。
	p.SetEgressReady(nil)
	seen := map[string]bool{}
	for i := 0; i < 60; i++ {
		if a := p.Pick(); a != nil {
			seen[a.UID] = true
		}
	}
	if !seen["dead-egress"] {
		t.Fatal("未注入钩子时选号行为不应变化")
	}
	if n := p.NoPickForRealm("", "", nil); n.Egress != 0 {
		t.Fatalf("钩子为 nil 时不该计入 egress: %+v", n)
	}
}
