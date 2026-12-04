package proxypool

// 「没有可用代理」要说得出来是哪一类（issue #317）。
//
// 此前只有一句 no healthy proxy available，运维看到它会去怀疑线路是不是断了；
// 实际可能是节点全被手工停用、或者进程刚起还没探过。三类成因分别写在括号里。

import (
	"testing"
)

func TestSelectNoHealthyExplainsWhy(t *testing.T) {
	m := testManager(t, "")
	unhealthyID := addProxy(t, m, "http://1.2.3.4:8080")
	disabledID := addProxy(t, m, "http://5.6.7.8:8080")
	addProxy(t, m, "http://9.9.9.9:8080") // 从未探测：status 为空

	m.mu.Lock()
	m.health[unhealthyID] = health{status: "unhealthy"}
	for i := range m.data.Nodes {
		if m.data.Nodes[i].ID == disabledID {
			m.data.Nodes[i].Enabled = false
		}
	}
	m.mu.Unlock()

	// 本仓选路只排除「被判死」的节点（没探过的也放行，见 selectLocked 注释），随机池里
	// 还剩一条没探过时不会拒单；把账号钉死在不健康节点上走 fixed 分支——钉住的节点
	// 不可用时绝不能静默直连，必须报错并说清原因。
	if err := m.Bind("acct", Binding{Mode: "fixed", ProxyID: unhealthyID}); err != nil {
		t.Fatal(err)
	}
	_, _, err := m.selectLocked("acct", "cn")
	if err == nil {
		t.Fatal("没有任何 healthy 节点时应报错，不能静默直连")
	}
	want := "proxy route: no healthy proxy available (3 node(s): 1 unhealthy, 1 disabled, 1 not probed yet)"
	if err.Error() != want {
		t.Errorf("err=%q\nwant %q", err.Error(), want)
	}
}

// TestSelectAllowsPendingAtColdStart 随机池里「还没探过」的节点在进程刚起时必须可选：
// 原来要求 == "healthy"，重启后要等 success_threshold 轮探测才有 healthy，期间每个请求
// 都 503。这是本仓相对上游「严格 healthy 才可选」的有意偏离（配合 noteTraffic 把真打不通
// 的节点判死 + 代理失败换号）。上游若改成同样的判据，这条测试可删。
func TestSelectAllowsPendingAtColdStart(t *testing.T) {
	m := testManager(t, "")
	addProxy(t, m, "http://9.9.9.9:8080") // 从未探测：status 为空
	n, ok, err := m.selectLocked("acct", "cn")
	if err != nil {
		t.Fatalf("没探过的节点应可选，得到 err=%v", err)
	}
	if !ok || n.ID == "" {
		t.Fatal("没探过的节点应被选中")
	}
}
