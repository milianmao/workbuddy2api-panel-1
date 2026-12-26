// presence_test.go 钉住存在链的节奏与状态机。
//
// 每条用例对应 app.asar main/connector-harness-marketplace.js 里一处会改变线上行为的
// 分支：report 每指纹一次、reportAccepted 才落标记、clampIntervalMs 的夹取、
// 404/501 的 30 分钟长退避、退避阶梯、stopUntilNextLogin 的「等重登」语义、
// restoreSettled 决定登出时清不清标记。这些走反了线上表现是「设备反复上报」或
// 「refresh 被拒后心跳还在打」——都不是编译期能发现的东西。
package presence

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/deviceid"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

// 真实账号池必须满足本包的依赖面（少一个方法就是装配期编译错误）。
var _ Accounts = (*pool.Pool)(nil)

const (
	testUID = "u-1"
	testEnt = "e-1"
	testHW  = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
)

// ---- 服务端记录器 ----

type hit struct {
	path   string
	header http.Header
}

type recorder struct {
	mu      sync.Mutex
	hits    []hit
	respond func(path string, w http.ResponseWriter)
}

func (r *recorder) handler(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.hits = append(r.hits, hit{path: req.URL.Path, header: req.Header.Clone()})
	fn := r.respond
	r.mu.Unlock()
	if fn != nil {
		fn(req.URL.Path, w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"code":0}`)
}

func (r *recorder) set(fn func(path string, w http.ResponseWriter)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.respond = fn
}

func (r *recorder) count(path string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, h := range r.hits {
		if h.path == path {
			n++
		}
	}
	return n
}

func (r *recorder) last(path string) (hit, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.hits) - 1; i >= 0; i-- {
		if r.hits[i].path == path {
			return r.hits[i], true
		}
	}
	return hit{}, false
}

// ---- 账号池替身 ----

type fakeAccounts struct {
	mu    sync.Mutex
	order []string
	auths map[string]*auth.Auth
	stats map[string]pool.Status
}

func newFakeAccounts() *fakeAccounts {
	return &fakeAccounts{auths: map[string]*auth.Auth{}, stats: map[string]pool.Status{}}
}

func (f *fakeAccounts) put(a *auth.Auth, st pool.Status) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.auths[a.UID]; !ok {
		f.order = append(f.order, a.UID)
	}
	f.auths[a.UID] = a
	f.stats[a.UID] = st
}

// setAuth 换凭证（模拟重登拿到新 token），状态不动。
func (f *fakeAccounts) setAuth(a *auth.Auth) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.auths[a.UID] = a
}

func (f *fakeAccounts) setStatus(uid string, st pool.Status) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stats[uid] = st
}

func (f *fakeAccounts) drop(uid string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.auths, uid)
	delete(f.stats, uid)
	for i, u := range f.order {
		if u == uid {
			f.order = append(f.order[:i], f.order[i+1:]...)
			break
		}
	}
}

func (f *fakeAccounts) auth(uid string) *auth.Auth {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.auths[uid]
}

func (f *fakeAccounts) List() []pool.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]pool.Status, 0, len(f.order))
	for _, uid := range f.order {
		st := f.stats[uid]
		st.UID = uid
		out = append(out, st)
	}
	return out
}

func (f *fakeAccounts) Status(uid string) (pool.Status, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	st, ok := f.stats[uid]
	if !ok {
		return pool.Status{}, false
	}
	st.UID = uid
	return st, true
}

func (f *fakeAccounts) AuthByUID(uid string) *auth.Auth {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.auths[uid]
}

// ---- 夹具 ----

func newAuth(token string) *auth.Auth {
	return &auth.Auth{
		UID:          testUID,
		EnterpriseID: testEnt,
		AccessToken:  token,
		Domain:       "www.workbuddy.cn",
	}
}

type fixture struct {
	svc *Service
	acc *fakeAccounts
	rec *recorder
	uid string
	a   *auth.Auth
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	// 设备名/配置目录/覆盖值全部钉死：指纹必须可复现，标记断言才有意义。
	t.Setenv(deviceid.EnvDeviceName, "test-host")
	t.Setenv(deviceid.EnvDeviceID, "")
	t.Setenv(deviceid.EnvConfigDir, "")

	rec := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(rec.handler))
	t.Cleanup(srv.Close)

	acc := newFakeAccounts()
	a := newAuth("at-1")
	acc.put(a, pool.Status{})

	id := &deviceid.Identity{
		ConfigDir:  t.TempDir(),
		HardwareID: func() string { return testHW },
	}
	up := &upstream.Client{HTTP: srv.Client(), ChatBaseCN: srv.URL}
	svc := New(acc, up, id, t.TempDir())
	// 置为「恢复已完成」：首轮按 LoginDelay 排（不叠启动相位），登出清标记。
	svc.settled.Store(true)
	return &fixture{svc: svc, acc: acc, rec: rec, uid: testUID, a: a}
}

// start 起一条链并丢掉首轮排程，改由测试同步驱动 tick。
func (f *fixture) start(t *testing.T) *runner {
	t.Helper()
	r := f.svc.runnerFor(context.Background(), f.uid)
	r.onSession(f.acc.auth(f.uid))
	takeDelay(t, r)
	return r
}

// takeDelay 读走最近一次排程的延迟并撤掉定时器（避免测试期间后台自己再打一轮）。
func takeDelay(t *testing.T, r *runner) time.Duration {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clearTimerLocked()
	return r.lastDelay
}

// tickAndDelay 同步跑一轮并返回它排的下一轮延迟。
func tickAndDelay(t *testing.T, r *runner) time.Duration {
	t.Helper()
	r.tick()
	return takeDelay(t, r)
}

type state struct {
	stopped, disposed, pending bool
	failures                   int
	lastDelay                  time.Duration
	gen                        uint64
}

func snapshot(r *runner) state {
	r.mu.Lock()
	defer r.mu.Unlock()
	return state{
		stopped:   r.stopped,
		disposed:  r.disposed,
		pending:   r.timer != nil,
		failures:  r.failures,
		lastDelay: r.lastDelay,
		gen:       r.gen,
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("等待条件超时")
}

// ---- 纯函数 ----

// TestClampInterval 对齐 clampIntervalMs：缺省 30s，其余夹到 [10s, 3600s]。
func TestClampInterval(t *testing.T) {
	s := New(newFakeAccounts(), &upstream.Client{}, nil, t.TempDir())
	cases := []struct {
		name string
		sec  float64
		ok   bool
		want time.Duration
	}{
		{"上游没给", 0, false, 30 * time.Second},
		{"给了 0", 0, true, 30 * time.Second},
		{"给了负数", -5, true, 30 * time.Second},
		{"低于下限", 5, true, 10 * time.Second},
		{"等于下限", 10, true, 10 * time.Second},
		{"区间内", 60, true, 60 * time.Second},
		{"小数", 30.5, true, 30500 * time.Millisecond},
		{"等于上限", 3600, true, 3600 * time.Second},
		{"高于上限", 7200, true, 3600 * time.Second},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := s.clampInterval(c.sec, c.ok); got != c.want {
				t.Errorf("clampInterval(%v,%v)=%v want %v", c.sec, c.ok, got, c.want)
			}
		})
	}
}

// TestBackoff 对齐 `Math.min(ds, us * 2 ** Math.min(failures-1, 4))`。
func TestBackoff(t *testing.T) {
	s := New(newFakeAccounts(), &upstream.Client{}, nil, t.TempDir())
	want := map[int]time.Duration{
		0: 30 * time.Second, // n<0 归零
		1: 30 * time.Second,
		2: 60 * time.Second,
		3: 120 * time.Second,
		4: 240 * time.Second,
		5: 300 * time.Second, // 30s<<4 = 480s，被 ds 压到 300s
		6: 300 * time.Second,
		9: 300 * time.Second,
	}
	for failures, w := range want {
		if got := s.backoff(failures); got != w {
			t.Errorf("backoff(%d)=%v want %v", failures, got, w)
		}
	}
}

// TestPresenceMarkerName 标记名不许带路径分隔符，且净化后不能撞名。
func TestPresenceMarkerName(t *testing.T) {
	// 净化会把 `a/b` 与 `a_b` 压成同一个前缀——没有 hash 后缀就是两个号共用一份标记。
	if presenceMarkerName("a/b") == presenceMarkerName("a_b") {
		t.Error("净化后撞名：不同 uid 必须落到不同标记文件")
	}
	for _, uid := range []string{"a/b", "..", "c:\\x", "u-1", strings.Repeat("x", 200)} {
		name := presenceMarkerName(uid)
		if strings.ContainsAny(name, `/\:`) {
			t.Errorf("presenceMarkerName(%q)=%q 含路径分隔符", uid, name)
		}
		if !strings.HasSuffix(name, ".device-report") {
			t.Errorf("presenceMarkerName(%q)=%q 后缀不对", uid, name)
		}
		if len(name) > 100 {
			t.Errorf("presenceMarkerName(%q) 长度 %d 过长", uid, len(name))
		}
	}
	if presenceMarkerName("u-1") != presenceMarkerName("u-1") {
		t.Error("同一 uid 的标记名必须稳定")
	}
}

// TestStagger 首轮相位按 uid 确定性落在 [0, StartupSpread) 内。
func TestStagger(t *testing.T) {
	s := New(newFakeAccounts(), &upstream.Client{}, nil, t.TempDir())
	first := s.stagger("u-1")
	if first != s.stagger("u-1") {
		t.Error("同一 uid 的相位必须可复现（不引入随机源）")
	}
	if first < 0 || first >= s.StartupSpread {
		t.Errorf("stagger=%v 越界 [0,%v)", first, s.StartupSpread)
	}
	s.StartupSpread = 0
	if got := s.stagger("u-1"); got != 0 {
		t.Errorf("StartupSpread=0 时 stagger=%v want 0", got)
	}
}

// TestIdentityOf 对齐 `${uid}|${enterpriseId}`。
func TestIdentityOf(t *testing.T) {
	if got := identityOf(nil); got != "|" {
		t.Errorf("identityOf(nil)=%q want |", got)
	}
	if got := identityOf(&auth.Auth{UID: "u", EnterpriseID: "e"}); got != "u|e" {
		t.Errorf("identityOf=%q want u|e", got)
	}
	if identityOf(&auth.Auth{UID: "u"}) == identityOf(&auth.Auth{UID: "u", EnterpriseID: "e"}) {
		t.Error("企业 id 变了必须算换身份")
	}
}

// ---- 一轮 tick 的形态 ----

// TestReportOncePerFingerprint 标记命中就跳过上报（上游按「这台机器报过没有」计一次）。
func TestReportOncePerFingerprint(t *testing.T) {
	f := newFixture(t)
	r := f.start(t)

	tickAndDelay(t, r)
	tickAndDelay(t, r)
	tickAndDelay(t, r)

	if got := f.rec.count(upstream.PresenceReportPath); got != 1 {
		t.Errorf("report 次数=%d want 1（每指纹一次）", got)
	}
	if got := f.rec.count(upstream.PresenceHeartbeatPath); got != 3 {
		t.Errorf("heartbeat 次数=%d want 3（每轮一次）", got)
	}
	fp := f.svc.identity.Fingerprint(testUID, testEnt)
	if !f.svc.markerFor(f.uid).Has(fp) {
		t.Error("上报成功后应落标记")
	}
}

// TestReportNotMarkedWhenRejected reportAccepted 为假 / 非 2xx 都不落标记 ⇒ 下轮重报。
func TestReportNotMarkedWhenRejected(t *testing.T) {
	cases := []struct {
		name string
		body string
		code int
	}{
		{"code 非零", `{"code":1}`, http.StatusOK},
		{"code 为 null", `{"code":null}`, http.StatusOK},
		{"非 2xx", `{"code":0}`, http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			f.rec.set(func(path string, w http.ResponseWriter) {
				w.Header().Set("Content-Type", "application/json")
				if path == upstream.PresenceReportPath {
					w.WriteHeader(c.code)
					_, _ = io.WriteString(w, c.body)
					return
				}
				_, _ = io.WriteString(w, `{"code":0}`)
			})
			r := f.start(t)
			tickAndDelay(t, r)
			tickAndDelay(t, r)

			if got := f.rec.count(upstream.PresenceReportPath); got != 2 {
				t.Errorf("report 次数=%d want 2（没落标记就该重报）", got)
			}
			fp := f.svc.identity.Fingerprint(testUID, testEnt)
			if f.svc.markerFor(f.uid).Has(fp) {
				t.Error("未被接受的上报不应落标记")
			}
		})
	}
}

// TestDeviceHeadersOnlyOnReport 设备头只挂 report（客户端白名单不含 heartbeat）。
func TestDeviceHeadersOnlyOnReport(t *testing.T) {
	f := newFixture(t)
	r := f.start(t)
	tickAndDelay(t, r)

	rep, ok := f.rec.last(upstream.PresenceReportPath)
	if !ok {
		t.Fatal("没收到 report")
	}
	if got := rep.header.Get(deviceid.HeaderDeviceID); got != testHW {
		t.Errorf("%s=%q want %q", deviceid.HeaderDeviceID, got, testHW)
	}
	if got := rep.header.Get(deviceid.HeaderChannelDeviceID); got != testHW {
		t.Errorf("%s=%q want %q（同值）", deviceid.HeaderChannelDeviceID, got, testHW)
	}
	if got := rep.header.Get(deviceid.HeaderDeviceName); got != "test-host" {
		t.Errorf("%s=%q want test-host", deviceid.HeaderDeviceName, got)
	}

	hb, ok := f.rec.last(upstream.PresenceHeartbeatPath)
	if !ok {
		t.Fatal("没收到 heartbeat")
	}
	for _, k := range []string{deviceid.HeaderDeviceID, deviceid.HeaderChannelDeviceID, deviceid.HeaderDeviceName} {
		if got := hb.header.Get(k); got != "" {
			t.Errorf("heartbeat 不该带 %s（真机不发），实际 %q", k, got)
		}
	}
}

// TestHeartbeatIntervalFromResponse 下一轮间隔取 next_heartbeat_seconds 并夹取。
func TestHeartbeatIntervalFromResponse(t *testing.T) {
	cases := []struct {
		name string
		body string
		want time.Duration
	}{
		{"顶层", `{"next_heartbeat_seconds":120}`, 120 * time.Second},
		{"data 层", `{"data":{"next_heartbeat_seconds":45}}`, 45 * time.Second},
		{"没给", `{"code":0}`, 30 * time.Second},
		{"字符串不算", `{"next_heartbeat_seconds":"60"}`, 30 * time.Second},
		{"低于下限", `{"next_heartbeat_seconds":5}`, 10 * time.Second},
		{"高于上限", `{"next_heartbeat_seconds":7200}`, 3600 * time.Second},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			f.rec.set(func(path string, w http.ResponseWriter) {
				w.Header().Set("Content-Type", "application/json")
				if path == upstream.PresenceHeartbeatPath {
					_, _ = io.WriteString(w, c.body)
					return
				}
				_, _ = io.WriteString(w, `{"code":0}`)
			})
			r := f.start(t)
			if got := tickAndDelay(t, r); got != c.want {
				t.Errorf("下一轮延迟=%v want %v", got, c.want)
			}
			if st := snapshot(r); st.failures != 0 {
				t.Errorf("成功一轮后 failures=%d want 0", st.failures)
			}
		})
	}
}

// TestNotFoundDelay 404/501 = 上游没有这个端点，30 分钟后再试且不计失败。
func TestNotFoundDelay(t *testing.T) {
	for _, code := range []int{http.StatusNotFound, http.StatusNotImplemented} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			f := newFixture(t)
			f.rec.set(func(path string, w http.ResponseWriter) {
				if path == upstream.PresenceHeartbeatPath {
					w.WriteHeader(code)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"code":0}`)
			})
			r := f.start(t)
			if got := tickAndDelay(t, r); got != 1800*time.Second {
				t.Errorf("延迟=%v want 1800s", got)
			}
			if st := snapshot(r); st.failures != 0 {
				t.Errorf("404/501 不该计失败，failures=%d", st.failures)
			}
		})
	}
}

// TestBackoffLadderThroughTick 连续失败走阶梯，成功后清零。
func TestBackoffLadderThroughTick(t *testing.T) {
	f := newFixture(t)
	failing := true
	f.rec.set(func(path string, w http.ResponseWriter) {
		if path == upstream.PresenceHeartbeatPath && failing {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":0}`)
	})
	r := f.start(t)

	want := []time.Duration{
		30 * time.Second, 60 * time.Second, 120 * time.Second,
		240 * time.Second, 300 * time.Second, 300 * time.Second,
	}
	for i, w := range want {
		if got := tickAndDelay(t, r); got != w {
			t.Fatalf("第 %d 次失败延迟=%v want %v", i+1, got, w)
		}
		if st := snapshot(r); st.failures != i+1 {
			t.Fatalf("第 %d 次失败后 failures=%d", i+1, st.failures)
		}
	}

	failing = false
	if got := tickAndDelay(t, r); got != 30*time.Second {
		t.Errorf("恢复后延迟=%v want 30s", got)
	}
	if st := snapshot(r); st.failures != 0 {
		t.Errorf("成功后 failures=%d want 0", st.failures)
	}
}

// TestTransportErrorGoesToBackoff 传输层失败（status 恒 0）走退避，不当成停链。
func TestTransportErrorGoesToBackoff(t *testing.T) {
	f := newFixture(t)
	// 指向一个已关闭的端口：拨号必失败。
	f.svc.up = &upstream.Client{HTTP: &http.Client{}, ChatBaseCN: "http://127.0.0.1:1"}
	r := f.start(t)

	if got := tickAndDelay(t, r); got != 30*time.Second {
		t.Errorf("延迟=%v want 30s（退避第一档）", got)
	}
	st := snapshot(r)
	if st.failures != 1 {
		t.Errorf("failures=%d want 1", st.failures)
	}
	if st.stopped {
		t.Error("传输失败不该停链（15s 超时同理）")
	}
}

// TestNoCredentialsReschedules 凭证不全时不发请求，按缺省间隔重排。
func TestNoCredentialsReschedules(t *testing.T) {
	f := newFixture(t)
	r := f.start(t)
	f.acc.setAuth(newAuth("")) // 池里的凭证被清空

	if got := tickAndDelay(t, r); got != 30*time.Second {
		t.Errorf("延迟=%v want 30s", got)
	}
	if n := len(f.rec.hits); n != 0 {
		t.Errorf("凭证不全时不该发请求，实际 %d 条", n)
	}
}

// ---- 状态机 ----

// TestStopUntilNextLogin 只认「身份变了」或「token 变了」，不自己复活。
func TestStopUntilNextLogin(t *testing.T) {
	f := newFixture(t)
	r := f.start(t)
	before := snapshot(r)

	r.stopUntilNextLogin()
	if st := snapshot(r); !st.stopped || st.pending {
		t.Fatalf("停链后应 stopped 且无定时器，实际 %+v", st)
	}

	// 同身份 + 同 token：继续停（refresh 被拒后等的是重登）。
	r.onSession(f.acc.auth(f.uid))
	if st := snapshot(r); !st.stopped || st.pending {
		t.Errorf("同身份同 token 不该复活，实际 %+v", st)
	}
	if st := snapshot(r); st.gen == before.gen {
		t.Error("停链应让本轮作废（gen 递增）")
	}

	// token 变了：复活。
	f.acc.setAuth(newAuth("at-2"))
	r.onSession(f.acc.auth(f.uid))
	st := snapshot(r)
	if st.stopped || !st.pending {
		t.Errorf("token 变了应复活并排程，实际 %+v", st)
	}
	if st.failures != 0 {
		t.Errorf("复活后 failures=%d want 0", st.failures)
	}
}

// TestStopUntilNextLoginRevivesOnIdentityChange 企业 id 变了也算重登。
func TestStopUntilNextLoginRevivesOnIdentityChange(t *testing.T) {
	f := newFixture(t)
	r := f.start(t)
	r.stopUntilNextLogin()

	reauth := newAuth("at-1") // token 没变
	reauth.EnterpriseID = "e-2"
	f.acc.setAuth(reauth)
	r.onSession(f.acc.auth(f.uid))

	if st := snapshot(r); st.stopped || !st.pending {
		t.Errorf("身份变了应复活，实际 %+v", st)
	}
}

// TestSameIdentityKeepsPhase 刷新成功不该打乱心跳相位（只记新 token，不重排）。
func TestSameIdentityKeepsPhase(t *testing.T) {
	f := newFixture(t)
	r := f.start(t)
	gen := snapshot(r).gen

	f.acc.setAuth(newAuth("at-2"))
	r.onSession(f.acc.auth(f.uid))

	st := snapshot(r)
	if st.gen != gen {
		t.Error("同身份在跑时不该重排（gen 不该变）")
	}
	if st.pending {
		t.Error("同身份在跑时不该新增定时器")
	}
}

// TestLogoutClearsMarkerOnlyAfterSettle 对齐 onSession 的 restoreSettled 判据。
func TestLogoutClearsMarkerOnlyAfterSettle(t *testing.T) {
	fp := func(s *Service) string { return s.identity.Fingerprint(testUID, testEnt) }

	t.Run("已恢复", func(t *testing.T) {
		f := newFixture(t)
		f.svc.markerFor(f.uid).Mark(fp(f.svc))
		r := f.svc.runnerFor(context.Background(), f.uid)
		r.onSession(newAuth("")) // 登出
		if f.svc.markerFor(f.uid).Has(fp(f.svc)) {
			t.Error("恢复完成后登出应清标记（下次登录必须重新上报设备）")
		}
	})

	t.Run("未恢复", func(t *testing.T) {
		f := newFixture(t)
		f.svc.settled.Store(false)
		f.svc.markerFor(f.uid).Mark(fp(f.svc))
		r := f.svc.runnerFor(context.Background(), f.uid)
		r.onSession(newAuth(""))
		if !f.svc.markerFor(f.uid).Has(fp(f.svc)) {
			t.Error("恢复未完成时登出不该清标记（客户端同款）")
		}
	})
}

// TestOnRestoreSettledClearsMarker 恢复完成那一刻仍无 token 的号清标记。
func TestOnRestoreSettledClearsMarker(t *testing.T) {
	f := newFixture(t)
	fp := f.svc.identity.Fingerprint(testUID, testEnt)
	f.svc.markerFor(f.uid).Mark(fp)

	f.acc.setAuth(newAuth(""))
	f.svc.reconcile(context.Background())
	f.svc.onRestoreSettled()

	if f.svc.markerFor(f.uid).Has(fp) {
		t.Error("恢复完成时无 token 应清标记")
	}
}

// TestReconcileStopsBeforeSession 停链先于 onSession：renew_dead 的号即便凭证齐全也停，
// 但换了 token 的重登号必须被拉回来（顺序反过来就错了）。
func TestReconcileStopsBeforeSession(t *testing.T) {
	f := newFixture(t)
	r := f.start(t)

	// renew_dead + token 没变 ⇒ 停。
	f.acc.setStatus(f.uid, pool.Status{RenewDead: true})
	f.svc.reconcile(context.Background())
	if st := snapshot(r); !st.stopped || st.pending {
		t.Errorf("renew_dead 且 token 未变应停链，实际 %+v", st)
	}

	// renew_dead 仍在，但重登换了 token ⇒ 拉回来。
	f.acc.setAuth(newAuth("at-2"))
	f.svc.reconcile(context.Background())
	if st := snapshot(r); st.stopped || !st.pending {
		t.Errorf("换了 token 的重登号应复活，实际 %+v", st)
	}
}

// TestReconcileFilters API Key / 禁用 / 出池的号不参与存在链。
func TestReconcileFilters(t *testing.T) {
	t.Run("API Key", func(t *testing.T) {
		f := newFixture(t)
		f.acc.setStatus(f.uid, pool.Status{APIKey: true})
		f.svc.reconcile(context.Background())
		if f.svc.Len() != 0 {
			t.Errorf("API Key 号不该起链，Len=%d", f.svc.Len())
		}
	})

	t.Run("禁用", func(t *testing.T) {
		f := newFixture(t)
		f.acc.setStatus(f.uid, pool.Status{Disabled: true})
		f.svc.reconcile(context.Background())
		if f.svc.Len() != 0 {
			t.Errorf("禁用号默认不该起链，Len=%d", f.svc.Len())
		}
	})

	t.Run("禁用但 IncludeDisabled", func(t *testing.T) {
		f := newFixture(t)
		f.svc.IncludeDisabled = true
		f.acc.setStatus(f.uid, pool.Status{Disabled: true})
		f.svc.reconcile(context.Background())
		if f.svc.Len() != 1 {
			t.Errorf("IncludeDisabled 时禁用号应起链，Len=%d", f.svc.Len())
		}
	})

	t.Run("出池", func(t *testing.T) {
		f := newFixture(t)
		r := f.start(t)
		f.acc.drop(f.uid)
		f.svc.reconcile(context.Background())
		if f.svc.Len() != 0 {
			t.Errorf("出池后应销毁链，Len=%d", f.svc.Len())
		}
		if st := snapshot(r); !st.disposed || st.pending {
			t.Errorf("出池的链应 disposed 且无定时器，实际 %+v", st)
		}
	})

	t.Run("多账号各自一条链", func(t *testing.T) {
		f := newFixture(t)
		other := &auth.Auth{UID: "u-2", EnterpriseID: testEnt, AccessToken: "at-x", Domain: "www.workbuddy.cn"}
		f.acc.put(other, pool.Status{})
		f.svc.reconcile(context.Background())
		if f.svc.Len() != 2 {
			t.Errorf("两个账号应有两条链，Len=%d", f.svc.Len())
		}
	})
}

// TestRunStopsAllOnCancel ctx 取消后停掉全部链并返回。
func TestRunStopsAllOnCancel(t *testing.T) {
	f := newFixture(t)
	// 首轮排程拉到一小时后：测试只看生命周期，不让后台真打请求。
	f.svc.settled.Store(false)
	f.svc.RestoreDelay = time.Hour
	f.svc.StartupSpread = 0
	f.svc.ReconcileInterval = 5 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { f.svc.Run(ctx); close(done) }()

	waitFor(t, func() bool { return f.svc.Len() == 1 })
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("ctx 取消后 Run 未返回")
	}
	if f.svc.Len() != 0 {
		t.Errorf("退出后应停掉全部链，Len=%d", f.svc.Len())
	}
}

// ---- 按需活跃模式（ActiveWindow > 0） ----

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newActiveFixture(t *testing.T, window time.Duration) (*fixture, *fakeClock) {
	t.Helper()
	f := newFixture(t)
	clk := newFakeClock()
	f.svc.ActiveWindow = window
	f.svc.WakeDelay = time.Hour // 同步驱动测试禁止后台定时器抢跑
	f.svc.Now = clk.Now
	return f, clk
}

// TestActiveWindowIdleDoesNotStart 空闲时 reconcile 不起链、不发任何请求。
func TestActiveWindowIdleDoesNotStart(t *testing.T) {
	f, _ := newActiveFixture(t, 5*time.Minute)
	f.svc.reconcile(context.Background())
	if got := f.svc.Len(); got != 0 {
		t.Fatalf("空闲时不应起链，Len=%d", got)
	}
	if n := len(f.rec.hits); n != 0 {
		t.Fatalf("空闲时不应发请求，hits=%d", n)
	}
}

// TestActiveWindowTouchStartsAndExpires Touch 立刻起链；超窗后停链但保留上报标记；
// 再次 Touch 唤醒跳过重复 report 继续 heartbeat。
func TestActiveWindowTouchStartsAndExpires(t *testing.T) {
	f, clk := newActiveFixture(t, 5*time.Minute)
	f.svc.reconcile(context.Background())

	f.svc.Touch(f.uid)
	if got := f.svc.Len(); got != 1 {
		t.Fatalf("Touch 后应立即起链，Len=%d", got)
	}
	r := f.svc.runnerFor(context.Background(), f.uid)
	takeDelay(t, r)
	tickAndDelay(t, r)
	if got := f.rec.count(upstream.PresenceReportPath); got != 1 {
		t.Fatalf("首次激活 report 次数=%d want 1", got)
	}
	if got := f.rec.count(upstream.PresenceHeartbeatPath); got != 1 {
		t.Fatalf("首次激活 heartbeat 次数=%d want 1", got)
	}
	fp := f.svc.identity.Fingerprint(testUID, testEnt)
	if !f.svc.markerFor(f.uid).Has(fp) {
		t.Fatal("首次上报后应落标记")
	}

	// 推进 4m59s：仍在窗口内，不回收。
	clk.Advance(5*time.Minute - time.Second)
	f.svc.reconcile(context.Background())
	if got := f.svc.Len(); got != 1 {
		t.Fatalf("未超窗不应回收，Len=%d", got)
	}

	// 再推进 2s（累计 5m01s）：超窗回收，但保留上报标记。
	clk.Advance(2 * time.Second)
	f.svc.reconcile(context.Background())
	if got := f.svc.Len(); got != 0 {
		t.Fatalf("超窗应停链，Len=%d", got)
	}
	if !f.svc.markerFor(f.uid).Has(fp) {
		t.Fatal("空闲停链不应清除设备上报标记")
	}
	if st := snapshot(r); !st.disposed || st.pending {
		t.Fatalf("回收后的 runner 应 disposed 且无定时器，实际 %+v", st)
	}

	// 再次 Touch 唤醒：跳过重复 report，继续发 heartbeat。
	f.svc.Touch(f.uid)
	r2 := f.svc.runnerFor(context.Background(), f.uid)
	takeDelay(t, r2)
	tickAndDelay(t, r2)
	if got := f.rec.count(upstream.PresenceReportPath); got != 1 {
		t.Fatalf("再次唤醒不应重复 report，实际 %d", got)
	}
	if got := f.rec.count(upstream.PresenceHeartbeatPath); got != 2 {
		t.Fatalf("再次唤醒应继续 heartbeat，实际 %d", got)
	}
}

// TestActiveWindowInFlightKeepsAliveBeyondWindow 在途请求超过 ActiveWindow 期间保持存活；
// 在途归零后超过 ActiveWindow 正常回收。
func TestActiveWindowInFlightKeepsAliveBeyondWindow(t *testing.T) {
	f, clk := newActiveFixture(t, 5*time.Minute)
	f.svc.reconcile(context.Background())

	f.acc.setStatus(f.uid, pool.Status{InFlight: 1})
	f.svc.reconcile(context.Background())
	if got := f.svc.Len(); got != 1 {
		t.Fatalf("在途请求应激活存在链，Len=%d", got)
	}
	r := f.svc.runnerFor(context.Background(), f.uid)
	takeDelay(t, r)
	tickAndDelay(t, r)

	clk.Advance(10 * time.Minute)
	f.svc.reconcile(context.Background())
	if got := f.svc.Len(); got != 1 {
		t.Fatalf("在途期间即使超 10m 也不应停链，Len=%d", got)
	}
	tickAndDelay(t, r)
	if got := f.rec.count(upstream.PresenceHeartbeatPath); got != 2 {
		t.Fatalf("在途期间应继续 heartbeat，实际 %d", got)
	}

	// 在途归零：刚刷新过 lastActive，立刻 reconcile 仍在窗口内；再推 5m01s 后停链。
	f.acc.setStatus(f.uid, pool.Status{InFlight: 0})
	f.svc.reconcile(context.Background())
	if got := f.svc.Len(); got != 1 {
		t.Fatalf("在途刚结束不应立刻停链，Len=%d", got)
	}
	clk.Advance(5*time.Minute + time.Second)
	f.svc.reconcile(context.Background())
	if got := f.svc.Len(); got != 0 {
		t.Fatalf("归零后超窗应停链，Len=%d", got)
	}
}

// TestActiveWindowTickEvictsWhenIdle 超过 ActiveWindow 后直接触发 tick 会就地回收且零请求。
func TestActiveWindowTickEvictsWhenIdle(t *testing.T) {
	f, clk := newActiveFixture(t, 5*time.Minute)
	f.svc.reconcile(context.Background())
	f.svc.Touch(f.uid)
	r := f.svc.runnerFor(context.Background(), f.uid)
	takeDelay(t, r)

	clk.Advance(5*time.Minute + time.Second)
	r.tick()

	if got := f.svc.Len(); got != 0 {
		t.Fatalf("tick 发现超窗应自回收，Len=%d", got)
	}
	if n := len(f.rec.hits); n != 0 {
		t.Fatalf("超窗 tick 不应发任何请求，hits=%d", n)
	}
	if st := snapshot(r); !st.disposed || st.pending {
		t.Fatalf("自回收后 runner 应 disposed 且无定时器，实际 %+v", st)
	}
}

// TestActiveWindowRenewDeadSurvivesIdleEviction renew_dead 账号空闲回收后同 token 再 Touch
// 不复活，换新 token 重登后才恢复。
func TestActiveWindowRenewDeadSurvivesIdleEviction(t *testing.T) {
	f, clk := newActiveFixture(t, 5*time.Minute)
	f.acc.setStatus(f.uid, pool.Status{RenewDead: true})
	f.svc.reconcile(context.Background())

	f.svc.Touch(f.uid)
	if r := f.svc.runnerFor(context.Background(), f.uid); r == nil || !snapshot(r).stopped || snapshot(r).pending {
		t.Fatalf("首次 Touch renew_dead 账号应保持停链")
	}

	// 空闲回收。
	clk.Advance(6 * time.Minute)
	f.svc.reconcile(context.Background())
	if got := f.svc.Len(); got != 0 {
		t.Fatalf("空闲 renew_dead runner 也应回收，Len=%d", got)
	}

	// 即使 Status.RenewDead 被意外清掉，同死 token 再 Touch 仍不得复活。
	f.acc.setStatus(f.uid, pool.Status{RenewDead: false})
	f.svc.Touch(f.uid)
	r := f.svc.runnerFor(context.Background(), f.uid)
	if st := snapshot(r); !st.stopped || st.pending {
		t.Fatalf("同死 token 再 Touch 不应复活，实际 %+v", st)
	}

	// 换新 token 重登后恢复。
	f.acc.setAuth(newAuth("at-2"))
	f.svc.Touch(f.uid)
	if st := snapshot(r); st.stopped || !st.pending {
		t.Fatalf("换新 token 后应复活并排程，实际 %+v", st)
	}
	takeDelay(t, r)
}

// TestTouchAfterStopAllDoesNotLeak Run 退出后再调 Touch 不得泄漏 runner。
func TestTouchAfterStopAllDoesNotLeak(t *testing.T) {
	f, _ := newActiveFixture(t, 5*time.Minute)
	f.svc.ReconcileInterval = 5 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { f.svc.Run(ctx); close(done) }()

	waitFor(t, func() bool { return f.svc.settled.Load() })
	if got := f.svc.Len(); got != 0 {
		t.Fatalf("按需模式启动时不应起链，Len=%d", got)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("ctx 取消后 Run 未返回")
	}

	f.svc.Touch(f.uid)
	if got := f.svc.Len(); got != 0 {
		t.Fatalf("stopAll 后 Touch 不得新建 runner，Len=%d", got)
	}
}

// TestPerAccountIdentityFor 不同账号按 IdentityFor 发送各自独立的设备 ID 与设备名。
func TestPerAccountIdentityFor(t *testing.T) {
	f := newFixture(t)
	u2 := &auth.Auth{UID: "u-2", EnterpriseID: testEnt, AccessToken: "at-2", Domain: "www.workbuddy.cn"}
	f.acc.put(u2, pool.Status{})
	f.svc.IdentityFor = func(uid string) *deviceid.Identity {
		if uid == "u-1" {
			return deviceid.Static("11111111-1111-4111-8111-111111111111", "DESKTOP-AAAAAAA")
		}
		return deviceid.Static("22222222-2222-4222-8222-222222222222", "DESKTOP-BBBBBBB")
	}

	r1 := f.svc.runnerFor(context.Background(), "u-1")
	r1.onSession(f.acc.auth("u-1"))
	takeDelay(t, r1)
	tickAndDelay(t, r1)

	r2 := f.svc.runnerFor(context.Background(), "u-2")
	r2.onSession(f.acc.auth("u-2"))
	takeDelay(t, r2)
	tickAndDelay(t, r2)

	f.rec.mu.Lock()
	defer f.rec.mu.Unlock()
	var ids, names []string
	for _, h := range f.rec.hits {
		if h.path == upstream.PresenceReportPath {
			ids = append(ids, h.header.Get(deviceid.HeaderDeviceID))
			names = append(names, h.header.Get(deviceid.HeaderDeviceName))
		}
	}
	if len(ids) != 2 || ids[0] == ids[1] || names[0] == names[1] {
		t.Fatalf("期望两账号设备头互不相同，ids=%v names=%v", ids, names)
	}
	if ids[0] != "11111111-1111-4111-8111-111111111111" || names[0] != "DESKTOP-AAAAAAA" {
		t.Fatalf("u-1 设备头错误: %v %v", ids[0], names[0])
	}
	if ids[1] != "22222222-2222-4222-8222-222222222222" || names[1] != "DESKTOP-BBBBBBB" {
		t.Fatalf("u-2 设备头错误: %v %v", ids[1], names[1])
	}
}

// TestActiveWindowWakeDelayDefaultZero 默认 WakeDelay=0 时 Touch 无需手动 tick 即自动发出 report+heartbeat。
func TestActiveWindowWakeDelayDefaultZero(t *testing.T) {
	f := newFixture(t)
	clk := newFakeClock()
	f.svc.ActiveWindow = 5 * time.Minute
	f.svc.Now = clk.Now
	f.svc.LoginDelay = time.Hour // 确认按需模式走的是 WakeDelay(0) 而非 LoginDelay

	f.svc.reconcile(context.Background())
	f.svc.Touch(f.uid)

	waitFor(t, func() bool {
		return f.rec.count(upstream.PresenceReportPath) == 1 &&
			f.rec.count(upstream.PresenceHeartbeatPath) == 1
	})
	if r := f.svc.runnerFor(context.Background(), f.uid); r != nil {
		takeDelay(t, r)
	}
}
