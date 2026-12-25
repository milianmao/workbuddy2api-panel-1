package qimei

import (
	"os"
	"strings"
	"testing"
)

// TestLiveMint 打真 snowflake 签发一枚。默认跳过（CI 无外网、也不该每次都打上游）：
//
//	QIMEI_LIVE=1 go test ./internal/qimei/ -run TestLiveMint -v
//
// 断言只验形状，不验数值 —— 真值每次都不同。
func TestLiveMint(t *testing.T) {
	if os.Getenv("QIMEI_LIVE") == "" {
		t.Skip("未设 QIMEI_LIVE，跳过真网签发")
	}
	uid := os.Getenv("QIMEI_LIVE_UID")
	if uid == "" {
		uid = "live-probe-00000000-0000-0000-0000-000000000000"
	}
	q, err := mint(t.Context(), ProfileFor(uid), nil)
	if err != nil {
		t.Fatalf("真网签发失败: %v", err)
	}
	if !len36Hex(q) {
		t.Fatalf("签发结果不是 36 位小写十六进制: %q", q)
	}
	// 真机/真签发的 qimei36 尾部有固定结构（17/17 样本）：pos24-28 ∈ {10001,30001}、
	// pos31 = 1、pos34-35 ∈ {16,17,18,19,1e}。hash 派生值撞上这个形状的概率约 1/52 万。
	tail := q[24:]
	if !strings.HasPrefix(tail, "10001") && !strings.HasPrefix(tail, "30001") {
		t.Errorf("qimei36 %s 的 pos24-28 = %s 不是 10001/30001，形状可疑", q, tail[:5])
	}
	if q[31] != '1' {
		t.Errorf("qimei36 %s 的 pos31 = %c 不是 1，形状可疑", q, q[31])
	}
	t.Logf("真网签发成功: %s", q)
}
