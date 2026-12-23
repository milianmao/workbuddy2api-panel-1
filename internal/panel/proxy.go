// proxy.go 面板代理池 API（#122 引擎版）。
//
// 分层：路由/健康/绑定全在上游 internal/proxypool.Manager（#122）；本层只做
// 「Manager 视图 + 机场订阅桥」的装配——订阅里的 vless/hysteria2 节点由
// internal/nodebridge 在本机开 socks5 监听，再以 socks5:// URL 形式喂给 Manager。
//
// UI 契约保持不变（前端仍按 proxy_id 绑定/解绑）：绑节点 = fixed，解绑 = random，
// 显式直连 = direct（面板暂未暴露，接口支持）。
package panel

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
	"github.com/misakano7545/workbuddy2api-panel/internal/usage"
)

// proxyImportMaxBytes 导入请求体上限（同进程，防一次粘贴打爆内存）。
const proxyImportMaxBytes = 4 << 20

// proxyItem 列表行（前端只用这些字段；不带凭据）。
type proxyItem struct {
	ID        string `json:"id"`
	Tag       string `json:"tag"`
	Type      string `json:"type"`
	Server    string `json:"server"`
	Port      int    `json:"port"`
	SubID     string `json:"sub_id"`
	Enabled   bool   `json:"enabled"`
	LatencyMS int    `json:"latency_ms"`
	CheckedAt int64  `json:"checked_at"`
	Fails     int    `json:"fails"`
	Accounts  int    `json:"accounts"`
	// Status 探测/真实流量得出的健康结论（healthy / unhealthy / pending / disabled）。
	// 之前这个字段根本不存在，面板与 API 都拿不到——节点在抖也只能靠翻日志猜。
	Status string `json:"status"`
	// LastError 最近一次失败原因（探测失败或真实请求失败），空 = 无。
	LastError string `json:"last_error"`
	// Successes 连续成功次数（探测 + 真实流量），用来判断「刚恢复还是本来就好」。
	Successes int `json:"successes"`
	// Exit 出口画像（国家 / 住宅或机房 / ISP / ASN），来自上游 3d0f293 的 ip-api 观测。
	// 空字段 = 不知道，不是「没问题」；前端只在 ip 非空时渲染这一行。
	Exit proxypool.ExitInfo `json:"exit"`
	// Name / BoundCount / RegionKey / RegionLabel：与上游 View 对齐的字段，供
	// 地区分组（proxyGroups / 按地区自动分配）与下拉选项文案使用；tag/accounts
	// 保留本仓旧字段名兼容既有前端与测试。
	Name        string `json:"name"`
	BoundCount  int    `json:"bound_count"`
	RegionKey   string `json:"region_key"`
	RegionLabel string `json:"region_label"`
}

// subItem 订阅行。
type subItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	URL        string `json:"url"`
	Count      int    `json:"count"`
	LastSyncAt int64  `json:"last_sync_at"`
}

// proxiesList GET /panel/api/proxies → {ok, proxies:[...], subs:[...]}。
func (p *Panel) proxiesList(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	snap := p.cfg.ProxyPool.Snapshot()
	items := make([]proxyItem, 0, len(snap.Proxies))
	for _, v := range snap.Proxies {
		it := proxyItem{
			ID:          v.ID,
			Tag:         v.Name,
			Type:        v.Protocol,
			Enabled:     v.Enabled,
			LatencyMS:   int(v.LatencyMS),
			CheckedAt:   v.CheckedAt.Unix(),
			Fails:       v.Failures,
			Accounts:    v.BoundCount,
			Status:      v.Status,
			LastError:   v.LastError,
			Successes:   v.Successes,
			Exit:        v.Exit,
			Name:        v.Name,
			BoundCount:  v.BoundCount,
			RegionKey:   v.RegionKey,
			RegionLabel: v.RegionLabel,
		}
		if p.cfg.NodeBridge != nil {
			if m, ok := p.cfg.NodeBridge.Meta(v.URL); ok {
				it.Tag, it.Type, it.Server, it.Port, it.SubID = m.Tag, m.Type, m.Server, m.Port, m.SubID
			}
		}
		items = append(items, it)
	}
	subs := []subItem{}
	if p.cfg.NodeBridge != nil {
		for _, s := range p.cfg.NodeBridge.Subs() {
			n := 0
			for _, it := range items {
				if it.SubID == s.ID {
					n++
				}
			}
			subs = append(subs, subItem{ID: s.ID, Name: s.Name, URL: s.URL, Count: n, LastSyncAt: s.LastSync})
		}
	}
	realms := snap.Realms
	if realms == nil {
		realms = map[string]proxypool.Binding{}
	}
	bindings := snap.Bindings
	if bindings == nil {
		bindings = map[string]proxypool.Binding{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "proxies": items, "subs": subs, "realms": realms,
		"bindings": bindings, "health": snap.Health})
}

// proxiesImport POST /panel/api/proxies {text} → {ok,total,imported,skipped,errors}。
// 只接受代理 URL（http/https/socks5/socks5h），一行一个——机场 Clash 订阅请走订阅接口。
func (p *Panel) proxiesImport(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := decodeLimitedJSON(w, r, proxyImportMaxBytes, &req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	res, err := p.cfg.ProxyPool.Import(req.Text)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	total, imported, skipped := len(res), 0, 0
	errs := []string{}
	for _, one := range res {
		switch one.Status {
		case "added":
			imported++
		case "duplicate":
			skipped++
		default:
			skipped++
			if one.Error != "" {
				errs = append(errs, one.Error)
			}
		}
	}
	log.Printf("panel: proxies import total=%d imported=%d skipped=%d errors=%d", total, imported, skipped, len(errs))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "total": total, "imported": imported, "skipped": skipped, "errors": errs})
}

// proxyDelete DELETE /panel/api/proxies/{id}（绑定该节点的账号自动解绑）。
func (p *Panel) proxyDelete(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	if err := p.cfg.ProxyPool.Delete(r.PathValue("id")); err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// proxyToggle POST /panel/api/proxies/{id}/toggle → {ok,enabled}。
func (p *Panel) proxyToggle(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	id := r.PathValue("id")
	var cur bool
	found := false
	for _, v := range p.cfg.ProxyPool.Snapshot().Proxies {
		if v.ID == id {
			cur, found = v.Enabled, true
			break
		}
	}
	if !found {
		writeErr(w, http.StatusNotFound, "proxy not found")
		return
	}
	next := !cur
	if err := p.cfg.ProxyPool.Update(id, proxypool.Input{Enabled: &next}); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "enabled": next})
}

// proxyTest POST /panel/api/proxies/{id}/test —— 异步探测，结果由列表轮询回显。
func (p *Panel) proxyTest(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	if err := p.cfg.ProxyPool.RequestCheck(r.PathValue("id")); err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// proxiesTestSel POST /panel/api/proxies/test_sel {ids} —— 批量异步探测。
func (p *Panel) proxiesTestSel(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := decodeLimitedJSON(w, r, 64<<10, &req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	results := make([]map[string]any, 0, len(req.IDs))
	for _, id := range req.IDs {
		if err := p.cfg.ProxyPool.RequestCheck(id); err != nil {
			results = append(results, map[string]any{"id": id, "ok": false, "error": err.Error()})
			continue
		}
		results = append(results, map[string]any{"id": id, "ok": true})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "results": results, "async": true})
}

// subscriptionCreate POST /panel/api/subscriptions {name,url}。
func (p *Panel) subscriptionCreate(w http.ResponseWriter, r *http.Request) {
	if p.cfg.NodeBridge == nil {
		writeErr(w, http.StatusNotImplemented, "node bridge not available")
		return
	}
	var req struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	if err := decodeLimitedJSON(w, r, 8<<10, &req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	if req.Name == "" {
		req.Name = "订阅"
	}
	sub, err := p.cfg.NodeBridge.AddSub(r.Context(), req.Name, req.URL)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	added := p.importBridgeNodes()
	rec := p.reconcileBridgePool()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": sub.ID, "imported": added,
		"removed": rec.Removed, "remapped": len(rec.Remapped), "unbound": len(rec.Unbound)})
}

// subscriptionUpdate PUT /panel/api/subscriptions/{id} {name,url}。
//
// 以前换订阅链接只有「删了重建」一条路，而删订阅会连带移除节点、把绑定这些节点的
// 账号打回随机出口——机场换 token 这种日常操作代价太大。这里先改记录，链接真的变了
// 才重新拉取：只改名不会打上游，也不会重排节点端口（节点 id 与订阅无关）。
func (p *Panel) subscriptionUpdate(w http.ResponseWriter, r *http.Request) {
	if p.cfg.NodeBridge == nil {
		writeErr(w, http.StatusNotImplemented, "node bridge not available")
		return
	}
	var req struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	}
	if err := decodeLimitedJSON(w, r, 8<<10, &req); err != nil {
		writeDecodeErr(w, err)
		return
	}
	sub, urlChanged, err := p.cfg.NodeBridge.UpdateSub(r.PathValue("id"), req.Name, req.URL)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "不存在") {
			status = http.StatusNotFound
		}
		writeErr(w, status, err.Error())
		return
	}
	resp := map[string]any{"ok": true, "id": sub.ID, "name": sub.Name, "url": sub.URL, "synced": false}
	if urlChanged {
		if _, serr := p.cfg.NodeBridge.Sync(r.Context(), sub.ID); serr != nil {
			// 记录已经改好并落盘了：同步失败降级成字段，别让整个保存看起来是失败的
			// （否则用户会反复重试，而重试也不会让机场返回得动）。
			resp["sync_error"] = serr.Error()
		} else {
			added := p.importBridgeNodes()
			rec := p.reconcileBridgePool()
			resp["synced"] = true
			resp["imported"] = added
			resp["removed"] = rec.Removed
			resp["remapped"] = len(rec.Remapped)
			resp["unbound"] = len(rec.Unbound)
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// subscriptionSync POST /panel/api/subscriptions/{id}/sync。
func (p *Panel) subscriptionSync(w http.ResponseWriter, r *http.Request) {
	if p.cfg.NodeBridge == nil {
		writeErr(w, http.StatusNotImplemented, "node bridge not available")
		return
	}
	id := r.PathValue("id")
	if _, err := p.cfg.NodeBridge.Sync(r.Context(), id); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	added := p.importBridgeNodes()
	rec := p.reconcileBridgePool()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "imported": added,
		"removed": rec.Removed, "remapped": len(rec.Remapped), "unbound": len(rec.Unbound)})
}

// subscriptionDelete DELETE /panel/api/subscriptions/{id}。
func (p *Panel) subscriptionDelete(w http.ResponseWriter, r *http.Request) {
	if p.cfg.NodeBridge == nil {
		writeErr(w, http.StatusNotImplemented, "node bridge not available")
		return
	}
	if err := p.cfg.NodeBridge.DelSub(r.PathValue("id")); err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// importBridgeNodes 把桥当前的 socks5 出口推进上游池（幂等：同 URL 视为 duplicate）。
func (p *Panel) importBridgeNodes() int {
	if p.cfg.NodeBridge == nil || p.cfg.ProxyPool == nil {
		return 0
	}
	text := p.cfg.NodeBridge.Lines()
	if text == "" {
		return 0
	}
	res, err := p.cfg.ProxyPool.Import(text)
	if err != nil {
		log.Printf("panel: import bridge nodes failed: %v", err)
		return 0
	}
	added := 0
	for _, one := range res {
		if one.Status == "added" {
			added++
		}
	}
	if added > 0 {
		log.Printf("panel: bridge imported %d node(s) into proxy pool", added)
	}
	p.reconcileBridgePool()
	return added
}

// reconcileBridgePool 让池跟订阅当前的真实出口集对齐：删掉已消失的节点，并把
// 指向它们的 fixed 绑定按节点名迁到同名新节点（迁不了就解绑回随机池）。
// 触发点：订阅新建/同步之后 —— Import 只增不删，不清就会留下永远探不通的僵尸行。
func (p *Panel) reconcileBridgePool() proxypool.ReconcileResult {
	var res proxypool.ReconcileResult
	if p.cfg.NodeBridge == nil || p.cfg.ProxyPool == nil {
		return res
	}
	res, err := p.cfg.ProxyPool.Reconcile(p.cfg.NodeBridge.Keep(), p.cfg.NodeBridge.TagForURL)
	if err != nil {
		log.Printf("panel: proxy pool reconcile failed: %v", err)
		return proxypool.ReconcileResult{}
	}
	if res.Skipped != "" {
		log.Printf("panel: proxy pool reconcile skipped: %s", res.Skipped)
		return res
	}
	if res.Removed > 0 || len(res.Remapped) > 0 || len(res.Unbound) > 0 {
		log.Printf("panel: pool reconcile removed=%d remapped=%d unbound=%d",
			res.Removed, len(res.Remapped), len(res.Unbound))
	}
	return res
}

// realmProxy PUT /panel/api/proxies/realm/{realm}
// body {"mode":"direct"} | {"mode":"random"} | {"mode":"fixed","proxy_id":"..."}
// 分区默认出口（issue #39 P3）：账号没显式绑定时按 realm 取它。
func (p *Panel) realmProxy(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	realm := r.PathValue("realm")
	if realm != "cn" && realm != "global" {
		writeErr(w, http.StatusBadRequest, "realm must be cn or global")
		return
	}
	var body struct {
		ProxyID string `json:"proxy_id"`
		Mode    string `json:"mode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	bind := proxypool.Binding{Mode: "random"}
	switch body.Mode {
	case "random":
	case "direct":
		bind = proxypool.Binding{Mode: "direct"}
	case "fixed":
		if body.ProxyID == "" {
			writeErr(w, http.StatusBadRequest, "proxy_id required")
			return
		}
		bind = proxypool.Binding{Mode: "fixed", ProxyID: body.ProxyID}
	default:
		writeErr(w, http.StatusBadRequest, "mode must be direct, random or fixed")
		return
	}
	if err := p.cfg.ProxyPool.BindRealm(realm, bind); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// proxyTagOfItem 节点 id → 展示 tag（优先机场订阅名，回落节点名）。
func (p *Panel) proxyTagOfItem(id string) string {
	if id == "" || p.cfg.ProxyPool == nil {
		return ""
	}
	for _, v := range p.cfg.ProxyPool.Snapshot().Proxies {
		if v.ID != id {
			continue
		}
		if p.cfg.NodeBridge != nil {
			if m, ok := p.cfg.NodeBridge.Meta(v.URL); ok && strings.TrimSpace(m.Tag) != "" {
				return m.Tag
			}
		}
		return v.Name
	}
	return ""
}

// proxyHealth PUT /panel/api/proxies/health：保存自动测活设置（含地区分配的
// max_bindings_per_proxy 与旧式自动绑定改绑 rebind_minutes）。
func (p *Panel) proxyHealth(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	var body proxypool.Settings
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if err := p.cfg.ProxyPool.Configure(body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// accountBindProxy POST /panel/api/accounts/{uid}/bind_proxy
// body {"proxy_id":"abc"}（绑定固定出口）/ {"proxy_id":""}（解绑=默认随机）
// / {"mode":"direct"}（强制直连）。
func (p *Panel) accountBindProxy(w http.ResponseWriter, r *http.Request) {
	if p.cfg.Pool == nil || p.cfg.ProxyPool == nil {
		writeErr(w, http.StatusNotImplemented, "pool not available")
		return
	}
	uid := r.PathValue("uid")
	if _, ok := p.cfg.Pool.Status(uid); !ok {
		writeErr(w, http.StatusNotFound, "account not found")
		return
	}
	var req struct {
		ProxyID string `json:"proxy_id"`
		Mode    string `json:"mode"`
		Region  string `json:"region"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if req.Mode == "region" {
		region := strings.TrimSpace(req.Region)
		if region == "" {
			writeErr(w, http.StatusBadRequest, "region is required")
			return
		}
		id, err := p.cfg.ProxyPool.BindAutoByRegion(uid, region)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("panel: bind_proxy uid=%s mode=region region=%q proxy_id=%q", uid, region, id)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "proxy_id": id, "mode": "region", "proxy_tag": p.proxyTagOfItem(id)})
		return
	}
	bind := proxypool.Binding{Mode: "random"}
	proxyTag := ""
	if req.Mode == "direct" {
		bind = proxypool.Binding{Mode: "direct"}
	} else if req.ProxyID != "" {
		if p.cfg.NodeBridge != nil {
			url := ""
			for _, v := range p.cfg.ProxyPool.Snapshot().Proxies {
				if v.ID == req.ProxyID {
					if m, ok := p.cfg.NodeBridge.Meta(v.URL); ok {
						proxyTag = m.Tag
					}
					url = v.URL
					break
				}
			}
			if url == "" {
				writeErr(w, http.StatusNotFound, "proxy not found")
				return
			}
		}
		bind = proxypool.Binding{Mode: "fixed", ProxyID: req.ProxyID}
	}
	if err := p.cfg.ProxyPool.Bind(uid, bind); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	log.Printf("panel: bind_proxy uid=%s mode=%s proxy_id=%q", uid, bind.Mode, bind.ProxyID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "proxy_tag": proxyTag, "mode": bind.Mode})
}

// proxyView overview 里每个账号的代理展示字段。
type proxyView struct {
	ProxyTag string
	ProxyOK  bool
	// ProxyID 固定出口时是节点 id（前端绑定弹窗的预选值）；direct/random 为空。
	ProxyID string
	// ProxyState 出口节点当前的可用性：healthy / unhealthy / pending / disabled /
	// missing（绑定指向已删节点）/ direct（显式直连）。前端靠它上色——
	// 绿=可用，黄=还没探测过，红=不通或已停用。proxy_ok 只表示「节点启用且存在」，
	// 不反映探测结论，所以这一格不能复用 proxy_ok。
	ProxyState string
	// ProxyLatency 该节点最近一次成功探测的延迟（ms）；0 = 没测过。
	ProxyLatency int64
	// ProxyError 该节点最近一次失败原因（截断，只用于 hover 提示「为什么红」）。
	ProxyError string
}

// proxyNodeState 单节点的可用性快照（overview 上色用）。
type proxyNodeState struct {
	Status    string
	Latency   int64
	LastError string
}

// proxyNodeStates 节点 id → 可用性。口径与 /panel/api/proxies 的 status 完全一致：
// 停用优先（disabled），其次探测结论，从没测过算 pending。
func (p *Panel) proxyNodeStates(snap proxypool.Snapshot) map[string]proxyNodeState {
	out := make(map[string]proxyNodeState, len(snap.Proxies))
	for _, v := range snap.Proxies {
		st := v.Status
		if st == "" {
			st = "pending"
		}
		if !v.Enabled {
			st = "disabled"
		}
		out[v.ID] = proxyNodeState{Status: st, Latency: v.LatencyMS, LastError: v.LastError}
	}
	return out
}

// clipErr 截断错误串：节点报错可能带整段 TLS / HTTP 状态行，hover 提示不需要全文。
func clipErr(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= 120 {
		return string(r)
	}
	return string(r[:120]) + "…"
}

// accountProxyViews 批量解出账号的 proxy_tag/proxy_ok（overview 注入用）。
// 绑定关系在上游池里（bindings[uid]），节点名经桥反查。
// proxyNodeTags 节点 id → 面板显示名 / 是否启用。桥能反查就用机场里的节点名，
// 反查不到（陈旧 URL）退回池里的原始名。
func (p *Panel) proxyNodeTags(snap proxypool.Snapshot) (map[string]string, map[string]bool) {
	tags := map[string]string{}
	enabled := map[string]bool{}
	for _, v := range snap.Proxies {
		name := v.Name
		if p.cfg.NodeBridge != nil {
			if m, ok := p.cfg.NodeBridge.Meta(v.URL); ok {
				name = m.Tag
			}
		}
		tags[v.ID], enabled[v.ID] = name, v.Enabled
	}
	return tags, enabled
}

func (p *Panel) accountProxyViews(snap proxypool.Snapshot) map[string]proxyView {
	views := map[string]proxyView{}
	tags, enabled := p.proxyNodeTags(snap)
	states := p.proxyNodeStates(snap)
	for uid, b := range snap.Bindings {
		switch b.Mode {
		case "direct":
			views[uid] = proxyView{ProxyTag: "直连", ProxyState: "direct"}
		case "fixed":
			if tag, ok := tags[b.ProxyID]; ok {
				v := proxyView{ProxyTag: tag, ProxyOK: enabled[b.ProxyID], ProxyID: b.ProxyID}
				if ns, ok := states[b.ProxyID]; ok {
					v.ProxyState, v.ProxyLatency, v.ProxyError = ns.Status, ns.Latency, clipErr(ns.LastError)
				}
				views[uid] = v
			} else {
				views[uid] = proxyView{ProxyTag: "节点已删除", ProxyState: "missing"}
			}
		}
	}
	return views
}

// overviewAccounts 账号池视图 + 代理注入 + 今日实测扣费积分注入。
func (p *Panel) overviewAccounts() []accountOverview {
	list := p.cfg.Pool.List()
	views := map[string]proxyView{}
	var snap proxypool.Snapshot
	var tags map[string]string
	var enabled map[string]bool
	var states map[string]proxyNodeState
	if p.cfg.ProxyPool != nil {
		snap = p.cfg.ProxyPool.Snapshot()
		views = p.accountProxyViews(snap)
		tags, enabled = p.proxyNodeTags(snap)
		states = p.proxyNodeStates(snap)
	}
	var credits map[string]usage.DayCredits
	if p.cfg.Usage != nil {
		credits = p.cfg.Usage.TodayCreditsByUID(time.Now())
	}
	out := make([]accountOverview, len(list))
	for i, st := range list {
		item := accountOverview{Status: st}
		// proxy_id 的唯一事实来源是代理池 bindings；state.json 里的 legacy
		// proxy_id 只在启动迁移时读一次，不能当运行时状态透出去。
		item.ProxyID = ""
		if v, ok := views[st.UID]; ok {
			item.ProxyTag = v.ProxyTag
			item.ProxyOK = v.ProxyOK
			item.ProxyID = v.ProxyID
			item.ProxyState = v.ProxyState
			item.ProxyLatency = v.ProxyLatency
			item.ProxyError = v.ProxyError
		}
		// 没有账号级绑定 → 按 realm 默认出口显示（issue #39 P3）。不补这一段，
		// 「分区默认 = 直连」的账号在面板上依旧写「随机」，又是一次文案骗人。
		if item.ProxyTag == "" {
			if rb, ok := snap.Realms[item.Realm]; ok {
				switch rb.Mode {
				case "direct":
					item.ProxyTag, item.ProxyOK, item.ProxyRealm = "直连", true, item.Realm
					item.ProxyState = "direct"
				case "fixed":
					if tag, ok := tags[rb.ProxyID]; ok {
						item.ProxyTag, item.ProxyOK = tag, enabled[rb.ProxyID]
						item.ProxyRealm = item.Realm
						if ns, ok := states[rb.ProxyID]; ok {
							item.ProxyState, item.ProxyLatency = ns.Status, ns.Latency
							item.ProxyError = clipErr(ns.LastError)
						}
					}
				}
			}
		}
		if p.cfg.Usage != nil {
			if dc, ok := credits[st.UID]; ok {
				if dc.Observed {
					v := dc.Credits
					item.CreditsUsedToday = &v
				}
			} else {
				zero := 0.0
				item.CreditsUsedToday = &zero
			}
		}
		out[i] = item
	}
	return out
}

// accountOverview overview 账号行：pool.Status 内联展开 + 代理注入字段 + 今日积分。
type accountOverview struct {
	pool.Status
	ProxyTag string `json:"proxy_tag,omitempty"`
	ProxyOK  bool   `json:"proxy_ok"`
	// ProxyState / ProxyLatency / ProxyError 供账号行「代理」格上色：
	// healthy 绿、pending 黄、unhealthy/disabled/missing 红。
	ProxyState   string `json:"proxy_state,omitempty"`
	ProxyLatency int64  `json:"proxy_latency,omitempty"`
	ProxyError   string `json:"proxy_error,omitempty"`
	// ProxyRealm 非空表示这行的出口来自 realm 默认（账号本身没绑定）：前端加「默认」角标。
	ProxyRealm       string   `json:"proxy_realm,omitempty"`
	CreditsUsedToday *float64 `json:"credits_used_today,omitempty"`
}

// decodeLimitedJSON 带上限的 JSON 解码：超限返回 errBodyTooLarge（调用方 413）。
func decodeLimitedJSON(w http.ResponseWriter, r *http.Request, limit int64, dst any) error {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(dst); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return errBodyTooLarge
		}
		return err
	}
	return nil
}

// errBodyTooLarge 请求体超过上限（413）。
var errBodyTooLarge = errors.New("request body too large")

// writeDecodeErr 统一解码错误出口：超限 413，其余 400。
func writeDecodeErr(w http.ResponseWriter, err error) {
	if errors.Is(err, errBodyTooLarge) {
		writeErr(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("request body too large (limit %d bytes)", proxyImportMaxBytes))
		return
	}
	writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
}

// proxiesImport POST /panel/api/proxies {"text":"<多行：URI 或 clash yaml>"}
// → {ok,total,imported,skipped,errors}。请求体与单次节点数均有上限（超限的节点数
