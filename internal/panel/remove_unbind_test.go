package panel

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
)

// TestAccountRemoveUnbindsProxy 删号必须连代理绑定一起清。
//
// 绑定只记在 data/proxy-pool.json 的 bindings 里（account uid → 节点），账号出池后
// 这条就再没人能认领：节点容量按 bindings 计数、每节点上限 5，于是每删一个绑过的号
// 就永久吃掉某节点 1/5 的容量，删得越多、新号越没地方绑。这里锁住「删号 → 解绑」。
func TestAccountRemoveUnbindsProxy(t *testing.T) {
	f := newProxyFixture(t)
	nodeID := f.nodeID(t, "node-one")
	if err := f.pp.Bind("u1", proxypool.Binding{Mode: "fixed", ProxyID: nodeID}); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.pp.Snapshot().Bindings["u1"]; !ok {
		t.Fatal("前置失败：绑定没写进上游池")
	}

	rec, body := doJSONReq(t, f.pn, http.MethodPost, "/panel/api/accounts/u1/remove", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("删号应 200，得到 %d %s", rec.Code, rec.Body.String())
	}
	if body["unbound"] != true {
		t.Fatalf("应回报 unbound=true，得到 %+v", body)
	}
	if _, ok := f.pp.Snapshot().Bindings["u1"]; ok {
		t.Fatal("删号后 bindings 里仍留着该号：节点容量被永久吃掉")
	}
	if _, ok := f.p.Status("u1"); ok {
		t.Fatal("号应已出池")
	}
	if _, ok := f.p.Status("u2"); !ok {
		t.Fatal("不该误伤别的账号")
	}
	for _, v := range f.pp.Snapshot().Proxies {
		if v.ID == nodeID && v.BoundCount != 0 {
			t.Fatalf("节点的 bound_count 应随解绑回 0，得到 %d", v.BoundCount)
		}
	}
}

// TestAccountRemoveWithoutBinding 没绑过的号照旧能删，且明确回报 unbound=false
// （前端/脚本据此区分「本来就没绑」和「解绑失败」）。
func TestAccountRemoveWithoutBinding(t *testing.T) {
	f := newProxyFixture(t)
	rec, body := doJSONReq(t, f.pn, http.MethodPost, "/panel/api/accounts/u2/remove", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("删号应 200，得到 %d %s", rec.Code, rec.Body.String())
	}
	if body["unbound"] != false {
		t.Fatalf("无绑定时应回报 unbound=false，得到 %+v", body)
	}
	if _, ok := f.p.Status("u2"); ok {
		t.Fatal("号应已出池")
	}
}

// TestAccountRemoveKeepsBindingWhenFileDeleteFails 凭证文件删不掉时保留绑定。
//
// 文件还在目录里 ⇒ 下一次目录热重载会把这台号原样拉回池里（issue #199），此时解绑
// 等于把用户手配的出口白送掉；宁可留一条 binding，也不要在重载后凭空换出口。
func TestAccountRemoveKeepsBindingWhenFileDeleteFails(t *testing.T) {
	f := newProxyFixture(t)
	nodeID := f.nodeID(t, "node-one")

	// 非空目录：os.Remove 会返回 ENOTEMPTY，稳定复现「凭证文件删不掉」。
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.p.Add(&auth.Auth{UID: "u3", AccessToken: "at", FilePath: dir})
	if err := f.pp.Bind("u3", proxypool.Binding{Mode: "fixed", ProxyID: nodeID}); err != nil {
		t.Fatal(err)
	}

	rec, body := doJSONReq(t, f.pn, http.MethodPost, "/panel/api/accounts/u3/remove", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("应 200（文件错误走 file_error 回报），得到 %d %s", rec.Code, rec.Body.String())
	}
	if msg, _ := body["file_error"].(string); msg == "" {
		t.Fatalf("应回报 file_error（凭证文件删不掉），得到 %+v", body)
	}
	if _, ok := f.pp.Snapshot().Bindings["u3"]; !ok {
		t.Fatal("文件没删掉 ⇒ 账号会被目录重载拉回，binding 必须保留")
	}
	if _, ok := body["unbound"]; ok {
		t.Fatalf("保绑定分支不该回报 unbound，得到 %+v", body)
	}
}
