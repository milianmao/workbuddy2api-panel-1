package panel

// 智能绑定（smart bind）：把「代理已经不行了」的存活账号，一次改绑到健康节点。
//
// 与 proxy_auto_rebind 后台循环互补：那边自动、保守（只认 unhealthy、每轮限量、带冷却），
// 这里是运维点按钮时的**确定性整批**——把此刻所有绑在失效节点上的存活号一次搬完。
// 选点口径照运维手工规则：
//   - 目标只取「启用 + healthy + 零失败 + 出口 IP 已知 + 延迟 ≤1300ms」的节点，
//     套餐文案行（剩余流量 / 到期时间）不算节点；
//   - 每节点最多 2 个、每出口 IP 最多 2 个（按该节点/该 IP 上全部 fixed 绑定计数）；
//   - 出口 IP 优先摊开（同 IP 上账号最少的节点先选）→ 节点自身绑定数 → 延迟最低。

import (
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/misakano7545/workbuddy2api-panel/internal/nodebridge"
	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
)

const (
	// smartBindMaxPerNode 单个节点允许绑定的账号上限（搬运后口径）。
	smartBindMaxPerNode = 2
	// smartBindMaxPerIP 单个出口 IP 允许绑定的账号上限：多个节点可能共用同一出口 IP
	// （同机房多入口），按出口 IP 计数才等于上游看到的「同一个出口」。
	smartBindMaxPerIP = 2
	// smartBindMaxLatencyMS 目标节点延迟上限；超过的节点不选（与运维手工口径一致）。
	smartBindMaxLatencyMS = 1300
)

// smartBindAccount 参与智能绑定的账号（调用方已过滤成存活号；字段只用于排序）。
type smartBindAccount struct {
	UID      string
	Nickname string
	// Active = auth ok 且没暂停：在服务的号优先挑节点。
	Active bool
	// Expiring 配置窗口内到期积分，多者优先（与 prefer_expiring 选号口径一致）。
	Expiring int64
}

// smartBindMove 一条成功的换绑（响应里给前端展示「谁从哪搬到哪」）。
type smartBindMove struct {
	UID       string `json:"uid"`
	Nickname  string `json:"nickname,omitempty"`
	FromNode  string `json:"from_node"`
	FromState string `json:"from_state"`
	ToNode    string `json:"to_node"`
	ToNodeID  string `json:"to_node_id"`
	ExitIP    string `json:"exit_ip,omitempty"`
	LatencyMS int64  `json:"latency_ms,omitempty"`
	// NodeCount / IPCount 搬完之后目标节点 / 目标出口 IP 上的绑定数（自证没超发）。
	NodeCount int `json:"node_count"`
	IPCount   int `json:"ip_count"`
}

// smartBindSkip 没搬成的账号及原因（「为什么这个号没换」必须能从响应里看出来）。
type smartBindSkip struct {
	UID      string `json:"uid"`
	Nickname string `json:"nickname,omitempty"`
	Reason   string `json:"reason"`
}

// planSmartBind 纯函数：算出智能绑定计划（不碰 Manager，策略可被单测钉死）。
//
// 判据：
//  1. 只看 fixed 绑定；节点「被删 / 停用 / 非 healthy / failures>0」= 代理不行了，
//     其余绑定（还健康的、直连、随机）一概不动；
//  2. 目标节点必须 enabled + healthy + failures==0 + 出口 IP 已知 + 延迟 ≤1300ms
//     + 非套餐文案行，且节点绑定数 <2、该出口 IP 绑定数 <2；
//  3. 选点顺序：同出口 IP 上账号最少的 → 节点自身绑定最少的 → 延迟最低 → id；
//  4. 没空位 → 记 skipped 并继续试下一个号（不为了「每个号都有代理」突破上限）。
func planSmartBind(views []proxypool.View, bindings map[string]proxypool.Binding,
	accounts []smartBindAccount, label func(proxypool.View) string) ([]smartBindMove, []smartBindSkip) {

	byID := make(map[string]proxypool.View, len(views))
	nodeCount := make(map[string]int, len(views))
	ipCount := map[string]int{}
	for _, v := range views {
		byID[v.ID] = v
		nodeCount[v.ID] = v.BoundCount
		if ip := strings.TrimSpace(v.Exit.IP); ip != "" {
			ipCount[ip] += v.BoundCount
		}
	}
	labelOf := func(v proxypool.View) string {
		if label != nil {
			return label(v)
		}
		if s := strings.TrimSpace(v.Name); s != "" {
			return s
		}
		return v.ID
	}

	type cand struct {
		id      string
		label   string
		ip      string
		latency int64
	}
	cands := make([]*cand, 0, len(views))
	for _, v := range views {
		if !v.Enabled || v.Status != "healthy" || v.Failures > 0 {
			continue
		}
		ip := strings.TrimSpace(v.Exit.IP)
		if ip == "" {
			continue // 不知道出口 IP 就没法按 IP 摊开（同 IP 多号是风控雷区）
		}
		if nodeCount[v.ID] >= smartBindMaxPerNode || ipCount[ip] >= smartBindMaxPerIP {
			continue
		}
		if v.LatencyMS <= 0 || v.LatencyMS > smartBindMaxLatencyMS {
			continue
		}
		lb := labelOf(v)
		if nodebridge.IsInfoOnlyTag(lb) {
			continue // 「剩余流量：1.89 TB」这类套餐文案行：拨得通但不是真节点
		}
		cands = append(cands, &cand{id: v.ID, label: lb, ip: ip, latency: v.LatencyMS})
	}
	// 基线排序（延迟低的在前，供同分时挑）；选点时还会按「此刻」的占用再算一次。
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].latency != cands[j].latency {
			return cands[i].latency < cands[j].latency
		}
		return cands[i].id < cands[j].id
	})
	// pick 挑此刻最合适的空位：出口 IP 占用最少 → 节点占用最少 → 延迟最低 → id。
	pick := func() *cand {
		var best *cand
		for _, c := range cands {
			if nodeCount[c.id] >= smartBindMaxPerNode || ipCount[c.ip] >= smartBindMaxPerIP {
				continue
			}
			if best == nil || ipCount[c.ip] < ipCount[best.ip] ||
				(ipCount[c.ip] == ipCount[best.ip] && (nodeCount[c.id] < nodeCount[best.id] ||
					(nodeCount[c.id] == nodeCount[best.id] && (c.latency < best.latency ||
						(c.latency == best.latency && c.id < best.id))))) {
				best = c
			}
		}
		return best
	}

	var moves []smartBindMove
	var skipped []smartBindSkip
	for _, a := range accounts {
		b, bound := bindings[a.UID]
		if !bound || b.Mode != "fixed" || b.ProxyID == "" {
			continue // 没绑定 / 直连 / 随机：不钉节点，不归这里管
		}
		v, ok := byID[b.ProxyID]
		why := ""
		switch {
		case !ok:
			why = "节点已不在池里"
		case !v.Enabled:
			why = "节点已停用"
		case v.Status != "healthy":
			why = "节点状态 " + v.Status
			if e := strings.TrimSpace(v.LastError); e != "" {
				why += "：" + e
			}
		case v.Failures > 0:
			why = "节点探活失败 " + strconv.Itoa(v.Failures) + " 次"
		}
		if why == "" {
			continue // 绑定还好着，不动
		}
		fromLabel := "（已删除的节点）"
		if ok {
			fromLabel = labelOf(v)
		}
		c := pick()
		if c == nil {
			skipped = append(skipped, smartBindSkip{UID: a.UID, Nickname: a.Nickname,
				Reason: "没有可用的健康节点空位（每节点 / 每出口 IP 上限 " + strconv.Itoa(smartBindMaxPerNode) + "）"})
			continue
		}
		nodeCount[c.id]++
		ipCount[c.ip]++
		moves = append(moves, smartBindMove{
			UID: a.UID, Nickname: a.Nickname, FromNode: fromLabel, FromState: why,
			ToNode: c.label, ToNodeID: c.id, ExitIP: c.ip, LatencyMS: c.latency,
			NodeCount: nodeCount[c.id], IPCount: ipCount[c.ip],
		})
	}
	return moves, skipped
}

// smartBindAccounts 参与智能绑定的账号集：全部「存活」（未禁用）账号，按优先级排序——
// 在服务（auth ok 且没暂停）的号先挑节点，其次按到期积分多的先（同 prefer_expiring）。
func (p *Panel) smartBindAccounts() []smartBindAccount {
	sts := p.cfg.Pool.List()
	out := make([]smartBindAccount, 0, len(sts))
	for _, st := range sts {
		if st.Disabled {
			continue
		}
		out = append(out, smartBindAccount{
			UID: st.UID, Nickname: st.Nickname,
			Active: st.AuthState == "ok" && !st.Paused, Expiring: st.CreditsExpiring,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Active != out[j].Active {
			return out[i].Active
		}
		if out[i].Expiring != out[j].Expiring {
			return out[i].Expiring > out[j].Expiring
		}
		return out[i].UID < out[j].UID
	})
	return out
}

// proxySmartBind POST /panel/api/proxies/smart_bind —— 智能绑定健康节点。
// 把「代理已经不行了」（节点被删 / 停用 / 非 healthy / 探活有失败）的存活账号，
// 一次改绑到健康节点（每节点 ≤2、每出口 IP ≤2、出口 IP 优先摊开、低延迟优先）。
func (p *Panel) proxySmartBind(w http.ResponseWriter, r *http.Request) {
	if p.cfg.ProxyPool == nil || p.cfg.Pool == nil {
		writeErr(w, http.StatusNotImplemented, "proxypool not available")
		return
	}
	snap := p.cfg.ProxyPool.Snapshot()
	accs := p.smartBindAccounts()
	moves, skipped := planSmartBind(snap.Proxies, snap.Bindings, accs, p.proxyLabel)

	applied := make([]smartBindMove, 0, len(moves))
	for _, mv := range moves {
		if err := p.cfg.ProxyPool.Bind(mv.UID, proxypool.Binding{Mode: "fixed", ProxyID: mv.ToNodeID}); err != nil {
			log.Printf("WARN: panel: smart bind uid=%s → %s 绑定失败: %v", mv.UID, mv.ToNodeID, err)
			skipped = append(skipped, smartBindSkip{UID: mv.UID, Nickname: mv.Nickname,
				Reason: "绑定失败：" + err.Error()})
			continue
		}
		applied = append(applied, mv)
		log.Printf("panel: smart bind uid=%s %s（%s）→ %s exit=%s (%d/%d)",
			mv.UID, mv.FromNode, mv.FromState, mv.ToNode, mv.ExitIP, mv.NodeCount, smartBindMaxPerNode)
	}
	if skipped == nil {
		skipped = []smartBindSkip{}
	}
	log.Printf("panel: smart bind 完成 checked=%d moved=%d skipped=%d", len(accs), len(applied), len(skipped))

	resp := map[string]any{
		"ok":            true,
		"checked":       len(accs),
		"moved":         applied,
		"moved_count":   len(applied),
		"skipped":       skipped,
		"skipped_count": len(skipped),
	}
	if len(applied) == 0 {
		if len(skipped) > 0 {
			resp["reason"] = "代理失效的号都换不了：没有可用的健康节点空位"
		} else {
			resp["reason"] = "没有需要换绑的账号（存活号的代理都健康）"
		}
	}
	writeJSON(w, http.StatusOK, resp)
}
