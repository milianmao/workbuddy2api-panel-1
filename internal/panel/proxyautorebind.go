package panel

import (
	"log"
	"sort"
	"strings"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/nodebridge"
	"github.com/misakano7545/workbuddy2api-panel/internal/proxypool"
)

// 自动换绑（auto-rebind）：号钉住的代理节点被判死时，把它换到健康节点。
//
// 为什么需要它：固定绑定是「这个号永远从这个出口出去」的承诺，而机场节点是会死的
// （订阅换机、中转抖动、单机宕机）。节点一死，钉在它上面的号就：
//  1. 请求在拨号前失败（proxy route: no healthy proxy available，do=0ms）——选号侧
//     已经被 Pool.selectable 的出口判据挡住，不会再产生 503；
//  2. 但号本身空转：不接单、余额/签到/活跃上报也打不出去（后台任务没有换号能力）。
//
// 人工换绑能救，可节点抖动是常态，靠人盯不住。所以这里按与导入自动绑定同一套选点
// 口径（每节点上限 + 出口 IP 摊开）自动搬：只搬「活号 + 死节点」这一种组合，
// 别的绑定一概不动。
const (
	proxyAutoRebindDefaultInterval = 5 * time.Minute
	proxyAutoRebindDefaultLatency  = 1300 // ms；与运维口径一致（>1.3s 的节点宁可不选）
	proxyAutoRebindDefaultPerRound = 3    // 每轮最多搬几个：一次全搬完会让出口 IP 集体跳变
	proxyAutoRebindDefaultCooldown = 15 * time.Minute
	proxyAutoRebindTick            = 30 * time.Second
)

// proxyRebindSettings 一轮换绑的生效参数（面板热配置 → 每轮重读）。
type proxyRebindSettings struct {
	enabled     bool
	cap         int // 每节点绑定上限
	interval    time.Duration
	latencyMS   int64
	maxPerRound int
	cooldown    time.Duration
}

// proxyRebindSettings 读当前生效设置（走 livecfg 快照，保存即生效）。
func (p *Panel) proxyRebindSettings() proxyRebindSettings {
	s := proxyRebindSettings{
		enabled:     true,
		cap:         importAutoBindDefaultMax,
		interval:    proxyAutoRebindDefaultInterval,
		latencyMS:   proxyAutoRebindDefaultLatency,
		maxPerRound: proxyAutoRebindDefaultPerRound,
		cooldown:    proxyAutoRebindDefaultCooldown,
	}
	if p.cfg.Live == nil {
		return s
	}
	snap := p.cfg.Live.Load()
	s.enabled = !snap.ProxyAutoRebindOff
	if snap.ProxyAutoRebindMaxPerProxy > 0 {
		s.cap = snap.ProxyAutoRebindMaxPerProxy
	}
	if snap.ProxyAutoRebindIntervalSeconds > 0 {
		s.interval = time.Duration(snap.ProxyAutoRebindIntervalSeconds) * time.Second
	}
	if snap.ProxyAutoRebindLatencyMS > 0 {
		s.latencyMS = int64(snap.ProxyAutoRebindLatencyMS)
	}
	if snap.ProxyAutoRebindMaxPerRound > 0 {
		s.maxPerRound = snap.ProxyAutoRebindMaxPerRound
	}
	if snap.ProxyAutoRebindCooldownSeconds > 0 {
		s.cooldown = time.Duration(snap.ProxyAutoRebindCooldownSeconds) * time.Second
	}
	return s
}

// StartProxyAutoRebind 起后台循环。done 关闭即退出（与 ReloadLoop 同口径）。
//
// 节奏：每 30s 看一次表，真正的扫描间隔由 panel.proxy_auto_rebind_interval_seconds
// 决定（缺省 5 分钟）。启动后第一次表到就扫一遍，重启后卡在死节点上的号不用等一轮。
func (p *Panel) StartProxyAutoRebind(done <-chan struct{}) {
	go func() {
		t := time.NewTicker(proxyAutoRebindTick)
		defer t.Stop()
		var last time.Time
		for {
			select {
			case <-done:
				return
			case <-t.C:
			}
			s := p.proxyRebindSettings()
			if !s.enabled {
				last = time.Time{}
				continue
			}
			if !last.IsZero() && time.Since(last) < s.interval {
				continue
			}
			last = time.Now()
			p.autoRebindOnce(s)
		}
	}()
}

// AutoRebindNow 立即扫一轮（运维/测试手动触发，返回搬了几个）。
func (p *Panel) AutoRebindNow() (moved, skipped int) {
	return p.autoRebindOnce(p.proxyRebindSettings())
}

// autoRebindOnce 执行一轮：算计划 → 落绑定 → 记冷却 → 打日志。
func (p *Panel) autoRebindOnce(s proxyRebindSettings) (moved, skipped int) {
	if p.cfg.ProxyPool == nil || p.cfg.Pool == nil {
		return 0, 0
	}
	snap := p.cfg.ProxyPool.Snapshot()
	now := time.Now()

	p.rebindMu.Lock()
	if p.rebindLast == nil {
		p.rebindLast = map[string]time.Time{}
	}
	for uid, at := range p.rebindLast {
		if now.Sub(at) > 24*time.Hour { // 只留一天的记录，别无限长
			delete(p.rebindLast, uid)
		}
	}
	last := make(map[string]time.Time, len(p.rebindLast))
	for uid, at := range p.rebindLast {
		last[uid] = at
	}
	p.rebindMu.Unlock()

	cooled := func(uid string) bool {
		at, ok := last[uid]
		return ok && now.Sub(at) < s.cooldown
	}
	// 只搬「还在池里、没被禁用/暂停」的号：禁用号搬了也不接单，白占目标节点容量。
	live := func(uid string) bool {
		st, ok := p.cfg.Pool.Status(uid)
		return ok && !st.Disabled && !st.Paused
	}

	moves, skipped := planAutoRebind(snap.Proxies, snap.Bindings, s, cooled, live, p.proxyLabel)
	for _, mv := range moves {
		if err := p.cfg.ProxyPool.Bind(mv.UID, proxypool.Binding{Mode: "fixed", ProxyID: mv.ToID}); err != nil {
			log.Printf("WARN: panel: proxy auto-rebind uid=%s → %s 绑定失败: %v", mv.UID, mv.ToID, err)
			skipped++
			continue
		}
		p.rebindMu.Lock()
		p.rebindLast[mv.UID] = time.Now()
		p.rebindMu.Unlock()
		moved++
		log.Printf("panel: proxy auto-rebind uid=%s %s（%s）→ %s exit=%s (%d/%d)",
			mv.UID, mv.FromLabel, mv.Why, mv.ToLabel, mv.ToIP, mv.ToCount, s.cap)
	}
	if moved > 0 {
		log.Printf("panel: proxy auto-rebind 完成 moved=%d skipped=%d 每节点上限=%d 冷却=%s",
			moved, skipped, s.cap, s.cooldown)
	}
	return moved, skipped
}

// rebindMove 一条换绑计划（planAutoRebind 的产物）。
type rebindMove struct {
	UID       string
	FromID    string
	FromLabel string
	FromIP    string
	Why       string
	ToID      string
	ToLabel   string
	ToIP      string
	ToCount   int // 搬完之后目标节点上的绑定数
}

// planAutoRebind 算出「哪些号该从哪个死节点搬到哪个健康节点」。
//
// 纯函数（只吃快照 + 判据，不碰 Manager），策略因此可以被单测钉死：
//  1. 只处理 fixed 绑定、且节点「已删 / 停用 / 被判 unhealthy」的活号；
//  2. 目标只取「启用 + 未判死（healthy 或还没探过）+ 未满 cap + 延迟达标」的节点，
//     套餐文案行不算节点；healthy 排在「还没探过」前面（刚启动那一轮不该盲选）；
//  3. 排序：知道出口 IP 的优先 → 同出口 IP 上账号最少的优先 → 节点自身最空的优先 →
//     延迟最低的优先（换绑的第一目的就是换 IP，所以先把「旧 IP 上已经很挤」的排除掉）；
//  4. 优先换到「出口 IP 与旧节点不同」的节点；没有别的 IP 才退一步接受同 IP
//     （至少把号从死节点上救回来）；
//  5. 每轮最多 maxPerRound 个，冷却中的号跳过。
func planAutoRebind(views []proxypool.View, bindings map[string]proxypool.Binding,
	s proxyRebindSettings, cooled func(uid string) bool, live func(uid string) bool,
	label func(proxypool.View) string) ([]rebindMove, int) {

	byID := make(map[string]proxypool.View, len(views))
	ipBound := map[string]int{}
	for _, v := range views {
		byID[v.ID] = v
		if ip := strings.TrimSpace(v.Exit.IP); ip != "" {
			ipBound[ip] += v.BoundCount
		}
	}

	// 死节点判据与 proxypool.EgressReady / selectLocked 对齐：已删 / 停用 / 被判死。
	deadWhy := func(id string) (string, bool) {
		v, ok := byID[id]
		if !ok {
			return "节点已不在池里", true
		}
		if !v.Enabled {
			return "节点已停用", true
		}
		if v.Status == "unhealthy" {
			if e := strings.TrimSpace(v.LastError); e != "" {
				return "节点被判死：" + e, true
			}
			return "节点被判死", true
		}
		return "", false
	}

	type victim struct {
		uid    string
		from   proxypool.View
		fromOK bool
		ip     string
		why    string
	}
	var vs []victim
	skipped := 0
	for uid, b := range bindings {
		if b.Mode != "fixed" || b.ProxyID == "" {
			continue
		}
		why, isDead := deadWhy(b.ProxyID)
		if !isDead {
			continue
		}
		if !live(uid) {
			continue // 禁用/暂停/不在池里：不占换绑预算
		}
		if cooled(uid) {
			skipped++
			continue
		}
		v, ok := byID[b.ProxyID]
		vs = append(vs, victim{uid: uid, from: v, fromOK: ok, ip: strings.TrimSpace(v.Exit.IP), why: why})
	}
	if len(vs) == 0 {
		return nil, skipped // 全是冷却中的号：数字要如实报出去，别吞掉
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i].uid < vs[j].uid })

	// 候选：启用 + 未判死（healthy / 还没探过）+ 有空位 + 延迟达标 + 非套餐文案行。
	// 「没探过」也允许当选：判死是证据，没测过不是证据（与 selectLocked 同口径），
	// 否则每次重启后到首轮探测完成之间，自动换绑会一动不动。
	cands := make([]*importBindCandidate, 0, len(views))
	for _, v := range views {
		if !v.Enabled || v.Status == "unhealthy" || v.BoundCount >= s.cap {
			continue
		}
		lb := v.ID
		if label != nil {
			lb = label(v)
			if nodebridge.IsInfoOnlyTag(lb) {
				continue // 「剩余流量：1.89 TB」这类套餐文案行：拨得通但不是真节点
			}
		}
		ip := strings.TrimSpace(v.Exit.IP)
		if s.latencyMS > 0 && v.LatencyMS > s.latencyMS {
			continue
		}
		cands = append(cands, &importBindCandidate{
			id: v.ID, label: lb, ip: ip, count: v.BoundCount,
			ipCount: ipBound[ip], healthy: v.Status == "healthy", latency: v.LatencyMS,
		})
	}
	// 排序：探过的优先 → 出口 IP 已知的优先（不知道 IP 就没法按 IP 摊开、也不保证换 IP）
	// → 同 IP 上账号最少的 → 节点自身最空的 → 延迟最低的。
	less := func(a, b *importBindCandidate) bool {
		if a.healthy != b.healthy {
			return a.healthy
		}
		ak, bk := a.ip != "", b.ip != ""
		if ak != bk {
			return ak
		}
		if a.ipCount != b.ipCount {
			return a.ipCount < b.ipCount
		}
		if a.count != b.count {
			return a.count < b.count
		}
		la, lb := a.latency, b.latency
		if la <= 0 {
			la = 1 << 30
		}
		if lb <= 0 {
			lb = 1 << 30
		}
		if la != lb {
			return la < lb
		}
		return a.id < b.id
	}
	sort.SliceStable(cands, func(i, j int) bool { return less(cands[i], cands[j]) })

	var moves []rebindMove
	for _, v := range vs {
		if len(moves) >= s.maxPerRound {
			skipped++
			continue
		}
		pick := pickRebindCandidate(cands, s.cap, v.from.ID, v.ip, true)
		if pick == nil {
			pick = pickRebindCandidate(cands, s.cap, v.from.ID, v.ip, false)
		}
		if pick == nil {
			skipped++
			continue
		}
		pick.count++
		for _, c := range cands {
			if pick.ip != "" && c.ip == pick.ip {
				c.ipCount++
			}
		}
		fromLabel := "（已删除的节点）"
		if v.fromOK && label != nil {
			fromLabel = label(v.from)
		}
		moves = append(moves, rebindMove{
			UID: v.uid, FromID: v.from.ID, FromLabel: fromLabel, FromIP: v.ip, Why: v.why,
			ToID: pick.id, ToLabel: pick.label, ToIP: pick.ip, ToCount: pick.count,
		})
	}
	return moves, skipped
}

// pickRebindCandidate 从已排序候选里挑第一个可用的：跳过旧节点、满额节点；
// requireOtherIP 时还要求出口 IP 与旧节点不同（任一未知则不作为排除理由）。
func pickRebindCandidate(cands []*importBindCandidate, cap int, fromID, fromIP string, requireOtherIP bool) *importBindCandidate {
	for _, c := range cands {
		if c.id == fromID || c.count >= cap {
			continue
		}
		if requireOtherIP && fromIP != "" && c.ip != "" && c.ip == fromIP {
			continue
		}
		return c
	}
	return nil
}
