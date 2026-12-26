// Package presence 会话存在链（对齐 WorkBuddy 桌面端 5.13.2 的 SessionPresenceService）。
//
// 5.13.2 起客户端在登录后多打两条请求：一次设备上报
// POST /v2/plugin/auth/sessions/report，之后按上游给的间隔打
// POST /v2/plugin/auth/sessions/heartbeat。面板此前整条链不存在——上游看到的是
// 「登录了却从不上线」的机器，这是「账号一直被踢下线」最直接的行为差异。
//
// 线上形态（base / 头 / 无 body / 响应语义）在 internal/upstream/presence.go；
// 本包只管**节奏与状态机**，逐条对齐 app.asar main/connector-harness-marketplace.js：
//
//	常量   os=10s 下限 · ss=3600s 上限 · cs=5s 启动 · ls=500ms 登录
//	       us=30s 缺省/退避基数 · ds=300s 退避上限 · fs=1800s（404/501）· ps=15s 超时
//	一轮   report（每指纹一次，标记命中就跳）→ heartbeat → 按 next_heartbeat_seconds 排下一轮
//	失败   404/501 → 30 分钟后再说；其余 failures++ → min(300s, 30s·2^min(failures-1,4))
//	停链   refresh 被拒 → stopUntilNextLogin：停到身份变了或 token 变了为止
//
// 与客户端的三处**刻意**差异（都不改任何一条线上报文）：
//
//  1. 客户端只有一个登录态，本包是 N 个 → 每账号一条独立链 + 一个 reconcile 循环增删。
//  2. 客户端 N=1 所以首轮固定 5s 后打；N 条链同一秒齐射是明显的机器特征，故
//     **仅在恢复路径**（进程启动、全池同时起链）把首轮在 [0, StartupSpread) 内按 uid
//     确定性错开。运行期新加的号不摊开——它等的是 reconcile 扫描，本来就不是同一秒
//     齐射，再叠一个随机相位只会把首次上报无谓地拖后。
//  3. 客户端靠 session 事件推送得知登录态变化；本包轮询池快照（ReconcileInterval），
//     代价是新加的号最坏要等一个扫描周期才有链。池的 List/Status 是纯内存读，
//     15s 一轮对几百个号的开销可忽略；不为此改 5 处入池调用点。
//
// 上报标记按账号分文件（<dir>/<净化uid>-<hash>.device-report）：客户端的单行标记文件
// 装不下 N 个账号的指纹，且不能与真实客户端共用同一份（面板与客户端同机部署时
// 会互相清标记）。
package presence

import (
	"context"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/deviceid"
	"github.com/misakano7545/workbuddy2api-panel/internal/logfmt"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

// 客户端常量（app.asar：os / ss / cs / ls / us / ds / fs / ps）。
const (
	defaultMinInterval     = 10 * time.Second
	defaultMaxInterval     = 3600 * time.Second
	defaultRestoreDelay    = 5 * time.Second
	defaultLoginDelay      = 500 * time.Millisecond
	defaultInterval        = 30 * time.Second
	defaultBackoffCap      = 300 * time.Second
	defaultNotFoundDelay   = 1800 * time.Second
	defaultTimeout         = 15 * time.Second
	defaultReconcilePeriod = 15 * time.Second
	defaultStartupSpread   = 60 * time.Second

	// maxBackoffShift 退避指数上限（客户端 `Math.min(this.failures-1,4)`）。
	maxBackoffShift = 4
)

// Accounts 是本包对账号池的全部依赖（*pool.Pool 天然满足）。
type Accounts interface {
	List() []pool.Status
	// Status 现读单个账号的当前状态：reconcile 用它判 renew_dead，
	// 不用 List() 的快照——快照与决策之间隔着一次 refresh，两者不一致时
	// 会把刚自证存活的号停掉。
	Status(uid string) (pool.Status, bool)
	AuthByUID(uid string) *auth.Auth
}

// Service 会话存在链调度器。
//
// 节奏参数是字段而非包常量：默认值由 New 填成客户端常量，测试可覆盖成 0 便于
// 同步驱动一轮——线上没有任何配置项暴露它们。
type Service struct {
	accounts Accounts
	up       *upstream.Client
	identity *deviceid.Identity
	dir      string

	MinInterval       time.Duration
	MaxInterval       time.Duration
	RestoreDelay      time.Duration
	LoginDelay        time.Duration
	DefaultInterval   time.Duration
	BackoffCap        time.Duration
	NotFoundDelay     time.Duration
	Timeout           time.Duration
	ReconcileInterval time.Duration
	StartupSpread     time.Duration

	// IncludeDisabled 让已禁用的号也保有存在链（对齐 schedule.include_disabled_in_tasks
	// 的既有语义：那个开关的存在理由就是「禁用只是停流量，不是停止一切上游保号行为」）。
	// 缺省 false：禁用号不出任何存在链请求。
	IncludeDisabled bool

	// ActiveWindow 按需活跃窗口：> 0 时仅对「有在途请求（InFlight > 0）」或最近 ActiveWindow
	// 内被 Touch 过的账号维持存在链，超时自动停链并保留设备上报标记；<= 0 时退回旧的
	// 全池常驻模式。
	ActiveWindow time.Duration

	// WakeDelay 按需活跃模式下 Touch 唤醒后首轮 report/heartbeat 的延迟（缺省 0 = 立即异步发出）。
	WakeDelay time.Duration

	// IdentityFor 按账号解析设备身份（nil 时回退 s.identity）。
	IdentityFor func(uid string) *deviceid.Identity

	// Now 可选时钟注入（nil 时使用 time.Now），供单测推进虚拟时间。
	Now func() time.Time

	// settled 对应客户端的 restoreSettled：池从磁盘恢复完成后才为真。
	// 假期间首轮按 RestoreDelay 排（客户端 5s）并摊开相位，且登出时不清上报标记。
	settled atomic.Bool

	mu           sync.Mutex
	runners      map[string]*runner
	lastActive   map[string]time.Time
	renewDeadKey map[string]string
	runCtx       context.Context
	closed       bool
}

// New 装配存在链。dir 是上报标记目录（与 state 文件同目录的子目录，持久化卷内）；
// identity 传 nil 时取 deviceid.Default()。
func New(accounts Accounts, up *upstream.Client, identity *deviceid.Identity, dir string) *Service {
	if identity == nil {
		identity = deviceid.Default()
	}
	return &Service{
		accounts:          accounts,
		up:                up,
		identity:          identity,
		dir:               dir,
		MinInterval:       defaultMinInterval,
		MaxInterval:       defaultMaxInterval,
		RestoreDelay:      defaultRestoreDelay,
		LoginDelay:        defaultLoginDelay,
		DefaultInterval:   defaultInterval,
		BackoffCap:        defaultBackoffCap,
		NotFoundDelay:     defaultNotFoundDelay,
		Timeout:           defaultTimeout,
		ReconcileInterval: defaultReconcilePeriod,
		StartupSpread:     defaultStartupSpread,
		runners:           map[string]*runner{},
		lastActive:        map[string]time.Time{},
		renewDeadKey:      map[string]string{},
	}
}

func (s *Service) identityFor(uid string) *deviceid.Identity {
	if s.IdentityFor != nil {
		if id := s.IdentityFor(uid); id != nil {
			return id
		}
	}
	return s.identity
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Run 起 reconcile 循环，ctx 取消时停掉全部链。
func (s *Service) Run(ctx context.Context) {
	s.mu.Lock()
	s.runCtx = ctx
	s.closed = false
	s.mu.Unlock()

	s.reconcile(ctx)
	s.settled.Store(true)
	s.onRestoreSettled()
	if s.ActiveWindow > 0 {
		log.Printf("[presence] 会话存在链已启用：按需激活（空闲 %v 停报，当前活跃 %d 个账号，标记目录 %s）", s.ActiveWindow, s.Len(), s.dir)
	} else {
		log.Printf("[presence] 会话存在链已启用：%d 个账号在线上报/心跳（标记目录 %s）", s.Len(), s.dir)
	}

	t := time.NewTicker(s.ReconcileInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			s.stopAll()
			return
		case <-t.C:
			s.reconcile(ctx)
		}
	}
}

// Touch 记录一次真实请求活动并按需立即启动存在链（不等待 reconcile 周期）。
// 若该账号链已在跑，仅刷新活跃时间，不打乱既有心跳相位。
func (s *Service) Touch(uid string) {
	if uid == "" {
		return
	}
	s.mu.Lock()
	s.lastActive[uid] = s.now()
	ctx := s.runCtx
	closed := s.closed
	s.mu.Unlock()
	if closed || ctx == nil || ctx.Err() != nil {
		return
	}
	st, ok := s.accounts.Status(uid)
	if !ok || st.APIKey || (st.Disabled && !s.IncludeDisabled) {
		return
	}
	a := s.accounts.AuthByUID(uid)
	if a == nil {
		return
	}
	s.syncAccount(ctx, uid, a, st.RenewDead)
}

func (s *Service) syncAccount(ctx context.Context, uid string, a *auth.Auth, renewDead bool) {
	r := s.runnerFor(ctx, uid)
	if r == nil {
		return
	}
	// 停链**先于** onSession：refresh 被拒 ⇒ 停；随后 onSession 只能靠
	// 「身份变了 / token 变了」把它拉回来（客户端同款）。反过来先 onSession
	// 再停，会把刚换上新 token 的重登号按停链处理。
	if renewDead {
		r.stopUntilNextLoginFor(a)
	}
	r.onSession(a)
}

func (s *Service) isActive(uid string) bool {
	if s.ActiveWindow <= 0 {
		return true
	}
	if cur, ok := s.accounts.Status(uid); ok && cur.InFlight > 0 {
		s.mu.Lock()
		s.lastActive[uid] = s.now()
		s.mu.Unlock()
		return true
	}
	s.mu.Lock()
	last, ok := s.lastActive[uid]
	now := s.now()
	s.mu.Unlock()
	return ok && now.Sub(last) <= s.ActiveWindow
}

// evictIdle 在 tick 发包前确认仍空闲时回收指定 runner；保留设备上报标记。
func (s *Service) evictIdle(uid string, target *runner) bool {
	if s.ActiveWindow <= 0 {
		return false
	}
	if cur, ok := s.accounts.Status(uid); ok && cur.InFlight > 0 {
		s.mu.Lock()
		s.lastActive[uid] = s.now()
		s.mu.Unlock()
		return false
	}
	s.mu.Lock()
	cur, ok := s.runners[uid]
	if !ok || cur != target {
		s.mu.Unlock()
		return false
	}
	if last, has := s.lastActive[uid]; has && s.now().Sub(last) <= s.ActiveWindow {
		s.mu.Unlock()
		return false
	}
	delete(s.runners, uid)
	delete(s.lastActive, uid)
	s.mu.Unlock()

	if key := cur.renewDeadIdentityKey(); key != "" {
		s.mu.Lock()
		if _, exists := s.runners[uid]; !exists {
			s.renewDeadKey[uid] = key
		}
		s.mu.Unlock()
	}
	cur.stop()
	return true
}

// Len 当前存活的链数（面板观测/测试用）。
func (s *Service) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.runners)
}

// reconcile 对齐客户端的 subscribeSession + onRefreshRejected：每个账号推一次会话
// 事件，renew_dead 的号额外停链；出池/禁用/API Key 的号销毁链。
// 按需活跃模式下仅保留在途或 ActiveWindow 内被 Touch 过的号，空闲超窗自动停链并保留上报标记。
//
// API Key 号没有登录态会话，心跳对它没有意义；禁用号默认不参与（见 IncludeDisabled）。
func (s *Service) reconcile(ctx context.Context) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if s.runCtx == nil {
		s.runCtx = ctx
	}
	s.mu.Unlock()

	eligible := make(map[string]bool)
	seen := make(map[string]bool)
	for _, st := range s.accounts.List() {
		if st.APIKey || (st.Disabled && !s.IncludeDisabled) {
			continue
		}
		a := s.accounts.AuthByUID(st.UID)
		if a == nil {
			continue
		}
		eligible[st.UID] = true
		renewDead := false
		inFlight := 0
		if cur, ok := s.accounts.Status(st.UID); ok {
			renewDead = cur.RenewDead
			inFlight = cur.InFlight
		}
		if s.ActiveWindow > 0 {
			now := s.now()
			s.mu.Lock()
			if inFlight > 0 {
				s.lastActive[st.UID] = now
			}
			last, hasLast := s.lastActive[st.UID]
			active := inFlight > 0 || (hasLast && now.Sub(last) <= s.ActiveWindow)
			s.mu.Unlock()
			if !active {
				continue
			}
		}
		seen[st.UID] = true
		s.syncAccount(ctx, st.UID, a, renewDead)
	}

	type stopEntry struct {
		uid           string
		r             *runner
		keepRenewDead bool
	}
	var toStop []stopEntry
	now := s.now()
	s.mu.Lock()
	for uid, r := range s.runners {
		if seen[uid] {
			continue
		}
		if eligible[uid] && s.ActiveWindow > 0 {
			if last, ok := s.lastActive[uid]; ok && now.Sub(last) <= s.ActiveWindow {
				// 扫描期间并发 Touch 刚续期：跳过本次回收。
				continue
			}
			toStop = append(toStop, stopEntry{uid: uid, r: r, keepRenewDead: true})
			delete(s.runners, uid)
			delete(s.lastActive, uid)
			continue
		}
		toStop = append(toStop, stopEntry{uid: uid, r: r, keepRenewDead: false})
		delete(s.runners, uid)
		delete(s.lastActive, uid)
		delete(s.renewDeadKey, uid)
	}
	for uid, last := range s.lastActive {
		if seen[uid] {
			continue
		}
		if !eligible[uid] || (s.ActiveWindow > 0 && now.Sub(last) > s.ActiveWindow) {
			delete(s.lastActive, uid)
		}
	}
	s.mu.Unlock()

	for _, item := range toStop {
		if item.keepRenewDead {
			if key := item.r.renewDeadIdentityKey(); key != "" {
				s.mu.Lock()
				if _, exists := s.runners[item.uid]; !exists {
					s.renewDeadKey[item.uid] = key
				}
				s.mu.Unlock()
			}
		}
		item.r.stop()
	}
}

// onRestoreSettled 对齐 onRestoreSettled：恢复完成那一刻，仍没有 access token 的
// 账号清掉上报标记——下次登录必须重新上报设备。
func (s *Service) onRestoreSettled() {
	seen := map[string]bool{}
	s.mu.Lock()
	rs := make([]*runner, 0, len(s.runners))
	for uid, r := range s.runners {
		seen[uid] = true
		rs = append(rs, r)
	}
	activeMode := s.ActiveWindow > 0
	s.mu.Unlock()
	for _, r := range rs {
		r.onRestoreSettled()
	}
	if activeMode {
		for _, st := range s.accounts.List() {
			if seen[st.UID] {
				continue
			}
			a := s.accounts.AuthByUID(st.UID)
			if a == nil || strings.TrimSpace(a.AccessTokenValue()) == "" {
				s.markerFor(st.UID).Clear()
			}
		}
	}
}

func (s *Service) stopAll() {
	s.mu.Lock()
	s.closed = true
	rs := make([]*runner, 0, len(s.runners))
	for _, r := range s.runners {
		rs = append(rs, r)
	}
	s.runners = map[string]*runner{}
	s.mu.Unlock()
	for _, r := range rs {
		r.stop()
	}
}

func (s *Service) runnerFor(ctx context.Context, uid string) *runner {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || ctx == nil || ctx.Err() != nil {
		return nil
	}
	if r, ok := s.runners[uid]; ok {
		return r
	}
	r := &runner{svc: s, uid: uid, ctx: ctx, stopped: true}
	if key, ok := s.renewDeadKey[uid]; ok {
		id, at, _ := strings.Cut(key, "\x00")
		r.identity = id
		r.accessToken = at
		r.stopped = true
		r.renewStopped = true
		r.renewLog = true
		delete(s.renewDeadKey, uid)
	}
	s.runners[uid] = r
	return r
}

func (s *Service) markerFor(uid string) deviceid.Marker {
	return deviceid.Marker{Path: filepath.Join(s.dir, presenceMarkerName(uid))}
}

// clampInterval 对齐 clampIntervalMs：
//
//	e===void 0 || e<=0 ? us : min(ss, max(os, e)) * 1e3
//
// 上游没给（ok=false）、给了非数值、或给了 <=0 的值 → 缺省 30s；其余夹到 [10s, 3600s]。
func (s *Service) clampInterval(sec float64, ok bool) time.Duration {
	if !ok || sec <= 0 {
		return s.DefaultInterval
	}
	lo, hi := s.MinInterval.Seconds(), s.MaxInterval.Seconds()
	if sec < lo {
		sec = lo
	}
	if sec > hi {
		sec = hi
	}
	return time.Duration(sec * float64(time.Second))
}

// backoff 对齐 `Math.min(ds, us * 2 ** Math.min(this.failures-1, 4))`。
func (s *Service) backoff(failures int) time.Duration {
	n := failures - 1
	if n < 0 {
		n = 0
	}
	if n > maxBackoffShift {
		n = maxBackoffShift
	}
	d := s.DefaultInterval << n
	if d > s.BackoffCap {
		d = s.BackoffCap
	}
	return d
}

// presenceMarkerName 标记文件名：uid 净化成安全字符集 + fnv32 后缀。
//
// 后缀是必须的——净化会把不同 uid 压成同一个名字（`a/b` 与 `a_b`），没有后缀
// 两个账号会共用一份标记，其中一个就永远不再上报设备。
func presenceMarkerName(uid string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(uid))
	safe := make([]byte, 0, len(uid))
	for i := 0; i < len(uid) && len(safe) < 64; i++ {
		c := uid[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
			safe = append(safe, c)
		default:
			safe = append(safe, '_')
		}
	}
	return fmt.Sprintf("%s-%08x.device-report", safe, h.Sum32())
}

// runner 单个账号的存在链，状态机逐条对齐客户端的 SessionPresenceService。
//
// gen 是「停链代数」：任何停链/重排路径都 +1 并 abort 在途请求，tick 用它识别
// 「我这一轮已被作废」。客户端靠 `this.stopped || r.signal.aborted` 判同一件事——
// 注意 axios 的 15s 超时**不会** abort 那个 signal，所以传输超时必须走退避而不是
// 当成停链，这个区分由 gen 承担：超时只是 ctx 到期（err != nil），gen 不变。
type runner struct {
	svc *Service
	uid string
	ctx context.Context

	mu          sync.Mutex
	timer       *time.Timer
	abort       context.CancelFunc
	gen         uint64
	stopped      bool
	disposed     bool
	renewStopped bool
	failures     int
	identity     string
	accessToken  string
	notFoundLog  bool
	renewLog     bool
	// lastDelay 最近一次排程的延迟（测试断言节奏用；线上不读）。
	lastDelay time.Duration
}

// onSession 对齐 onSession：会话事件驱动状态机。
func (r *runner) onSession(a *auth.Auth) {
	at := ""
	if a != nil {
		at = strings.TrimSpace(a.AccessTokenValue())
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.disposed {
		return
	}
	if at == "" {
		r.stopped = true
		r.renewStopped = false
		r.identity = ""
		r.accessToken = ""
		r.failures = 0
		r.clearTimerLocked()
		r.abortLocked()
		if r.svc.settled.Load() {
			r.svc.markerFor(r.uid).Clear()
		}
		return
	}
	id := identityOf(a)
	same := r.identity == id
	tokenChanged := r.accessToken != at
	if same && !r.stopped {
		// 同身份且在跑：只记下新 token，不重排（刷新成功不该把心跳相位打乱）。
		r.accessToken = at
		return
	}
	if same && r.stopped && !tokenChanged {
		// 停链中且 token 没变：继续停（refresh 被拒后等的是重登，不是自己复活）。
		return
	}
	r.identity = id
	r.accessToken = at
	r.stopped = false
	r.renewStopped = false
	r.failures = 0
	r.notFoundLog = false
	r.renewLog = false
	r.clearTimerLocked()
	r.abortLocked()
	d := r.svc.LoginDelay
	if r.svc.ActiveWindow > 0 {
		d = r.svc.WakeDelay
	} else if !r.svc.settled.Load() {
		// 恢复路径：全池同时起链，按 uid 摊开相位（见包注释第 2 条）。
		d = r.svc.RestoreDelay + r.svc.stagger(r.uid)
	}
	r.scheduleLocked(d)
}

// onRestoreSettled 对齐 onRestoreSettled：恢复完成时没有 token 就清标记。
func (r *runner) onRestoreSettled() {
	a := r.svc.accounts.AuthByUID(r.uid)
	if a == nil || strings.TrimSpace(a.AccessTokenValue()) == "" {
		r.svc.markerFor(r.uid).Clear()
	}
}

// stopUntilNextLogin 对齐 stopUntilNextLogin（onRefreshRejected 的订阅体）：
// 停链、清定时器、掐在途请求，**不清** identity/accessToken —— 所以只能靠
// 「身份变了」或「token 变了」重新拉起，与客户端一致。
func (r *runner) stopUntilNextLogin() {
	r.stopUntilNextLoginFor(nil)
}

func (r *runner) stopUntilNextLoginFor(a *auth.Auth) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.identity == "" && a != nil {
		r.identity = identityOf(a)
		r.accessToken = strings.TrimSpace(a.AccessTokenValue())
	}
	r.stopped = true
	r.renewStopped = true
	r.clearTimerLocked()
	r.abortLocked()
	if !r.renewLog {
		r.renewLog = true
		log.Printf("INFO: [presence] %s: refresh token 已被判死，存在链停到下次登录", logfmt.UID8(r.uid))
	}
}

func (r *runner) renewDeadIdentityKey() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.renewStopped || r.identity == "" {
		return ""
	}
	return r.identity + "\x00" + r.accessToken
}

// stop 销毁这条链（账号出池/禁用/进程退出）。
func (r *runner) stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopped = true
	r.disposed = true
	r.clearTimerLocked()
	r.abortLocked()
}

// tick 对齐 tick()：report → heartbeat → 排下一轮。
func (r *runner) tick() {
	r.mu.Lock()
	// 进 tick 即占用定时器槽位：清掉任何还挂着的定时器，避免「手动/异常触发的一轮」
	// 与「定时器触发的一轮」并存成两条链。
	r.clearTimerLocked()
	if r.stopped || r.disposed {
		r.mu.Unlock()
		return
	}
	gen := r.gen
	r.mu.Unlock()

	if !r.svc.isActive(r.uid) {
		if r.svc.evictIdle(r.uid, r) {
			return
		}
	}

	a := r.svc.accounts.AuthByUID(r.uid)
	var at, base string
	if a != nil {
		at = strings.TrimSpace(a.AccessTokenValue())
		base = r.svc.up.PresenceBase(a)
	}
	if a == nil || at == "" || base == "" {
		// 客户端同款：凭证/端点不全时按缺省间隔重排，不发请求。
		r.scheduleGen(gen, r.svc.DefaultInterval)
		return
	}

	ctx, cancel := context.WithTimeout(r.ctx, r.svc.Timeout)
	defer cancel()
	r.mu.Lock()
	if r.stopped || r.disposed || r.gen != gen {
		r.mu.Unlock()
		return
	}
	r.abort = cancel
	r.mu.Unlock()

	r.reportIfNeeded(ctx, a)
	if r.halted(gen) {
		return
	}

	resp, err := r.svc.up.PresencePost(ctx, a, upstream.PresenceHeartbeatPath, nil)
	if r.halted(gen) {
		return
	}
	if err == nil && resp.OK() {
		r.mu.Lock()
		r.failures = 0
		r.mu.Unlock()
		r.scheduleGen(gen, r.svc.clampInterval(resp.NextHeartbeatSeconds()))
		return
	}
	// 非 2xx 在 axios 侧是抛错，readHttpStatus 从 e.response.status 取码；
	// 传输层失败（err != nil，含 15s 超时）没有响应，status 恒 0 —— 两者都进退避，
	// 只有 404/501 例外：上游没有这个端点，30 分钟后再试。
	status := 0
	if err == nil {
		status = resp.Status
	}
	if status == http.StatusNotFound || status == http.StatusNotImplemented {
		r.mu.Lock()
		first := !r.notFoundLog
		r.notFoundLog = true
		r.mu.Unlock()
		if first {
			log.Printf("WARN: [presence] %s: 上游返回 %d（无存在链端点），改为 %v 后重试",
				logfmt.UID8(r.uid), status, r.svc.NotFoundDelay)
		}
		r.scheduleGen(gen, r.svc.NotFoundDelay)
		return
	}
	r.mu.Lock()
	r.failures++
	failures := r.failures
	r.mu.Unlock()
	r.scheduleGen(gen, r.svc.backoff(failures))
}

// reportIfNeeded 对齐 reportIfNeeded：指纹为空不发；标记命中跳过；上报成功且
// reportAccepted 才落标记。客户端整个 report 段被 try/catch 吞掉——本函数同样
// 不向上抛任何错误（失败只是「下次再报」）。
//
// 指纹与设备头同源（同一个 *deviceid.Identity）：设备 id 取不到时两者一起缺席，
// 标记也不会写——不会出现「头里没有设备 id、标记却记了已上报」的半截状态。
func (r *runner) reportIfNeeded(ctx context.Context, a *auth.Auth) {
	id := r.svc.identityFor(r.uid)
	fp := id.Fingerprint(a.UID, a.EnterpriseID)
	if fp == "" {
		return
	}
	m := r.svc.markerFor(r.uid)
	if m.Has(fp) {
		return
	}
	resp, err := r.svc.up.PresencePost(ctx, a, upstream.PresenceReportPath, id.ReportHeaders())
	// 非 2xx 在 axios 侧抛错 ⇒ 走不到 reportAccepted，也就不落标记。
	if err != nil || !resp.OK() || !resp.ReportAccepted() {
		return
	}
	if err := m.Mark(fp); err != nil {
		log.Printf("WARN: [presence] %s: 写上报标记失败: %v", logfmt.UID8(r.uid), err)
	}
}

func (r *runner) halted(gen uint64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stopped || r.disposed || r.gen != gen
}

// scheduleGen 只在「本轮仍然有效」时排下一轮。
//
// 为什么必须带 gen：tick 收尾时若 onSession/stopUntilNextLogin 恰好重排过定时器，
// 无条件 schedule 会把那条新排的定时器清掉换成退避值——表现是「刚重登就按退避
// 节奏打心跳」。客户端靠 `this.stopped||r.signal.aborted` 在同一处短路，gen 是
// 它的等价物。
func (r *runner) scheduleGen(gen uint64, d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.gen != gen {
		return
	}
	r.scheduleLocked(d)
}

func (r *runner) scheduleLocked(d time.Duration) {
	r.clearTimerLocked()
	if r.stopped || r.disposed {
		return
	}
	r.lastDelay = d
	r.timer = time.AfterFunc(d, r.tick)
}

func (r *runner) clearTimerLocked() {
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
}

// abortLocked 掐掉在途请求并让本轮作废。abort 故意不清：cancel 对已结束的 ctx
// 是空操作，留着还能让后到的 stop() 掐到尚未返回的 tick。
func (r *runner) abortLocked() {
	if r.abort != nil {
		r.abort()
	}
	r.gen++
}

// stagger 首轮相位：按 uid 确定性落在 [0, StartupSpread) 内，同一账号每次重启
// 取同一个偏移（不引入随机源，行为可复现）。
func (s *Service) stagger(uid string) time.Duration {
	if s.StartupSpread <= 0 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte("presence|" + uid))
	return time.Duration(int64(h.Sum32()) % int64(s.StartupSpread))
}

// identityOf 对齐 `${uid}|${enterpriseId}`：账号身份键。uid 或企业 id 变了就算
// 换了个身份，链要重排（客户端同款）。UID / EnterpriseID 不在 RefreshToken 的
// 改写集里（只动 token/domain/expiry），与 upstream 既有直读口径一致。
func identityOf(a *auth.Auth) string {
	if a == nil {
		return "|"
	}
	return a.UID + "|" + a.EnterpriseID
}
