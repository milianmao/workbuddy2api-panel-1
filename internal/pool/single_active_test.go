package pool

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
)

func TestSingleActiveReuseOverridesStrategiesAndPriorities(t *testing.T) {
	p := New("")
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(4)
	p.Add(&auth.Auth{UID: "a", Domain: "www.codebuddy.cn"})
	p.Add(&auth.Auth{UID: "b", Domain: "www.codebuddy.cn"})
	p.Add(&auth.Auth{UID: "c", Domain: "www.codebuddy.cn"})
	p.SetCredits("a", 100, 100)
	p.SetCredits("b", 900, 900)
	p.SetCredits("c", 900, 900)
	p.SetAccountPriority(map[string]int{"b": 1})

	// 先让 a 处于活跃状态（即使 b 优先级更高、余额更多，也必须复用 a）。
	if !p.Acquire("a") {
		t.Fatal("Acquire(a) 失败")
	}
	defer p.Release("a")

	// 即使开启 expiring_today_first 且 b 有今日到期桶，也不得拉起 b。
	_, bAt, _, tomorrowAt := todayBucketsOrSkip(t)
	p.SetCreditsSnapshot("b", todaySnapshot(900, 50, bAt, 850, tomorrowAt))
	p.SetExpiringTodayFirst(true)
	if p.HasExpiringFirstCandidate("m1", "cn") {
		t.Fatal("a 活跃时 HasExpiringFirstCandidate 不应把 b 当成可走硬路由的候选")
	}

	for _, strat := range []string{StrategyWeighted, StrategyRoundRobin, StrategySequentialExhaust} {
		p.SetStrategy(strat)
		got := p.PickAndAcquireForRealm(nil, "m1", "cn")
		if got == nil || got.UID != "a" {
			t.Fatalf("策略 %s 下应复用活跃号 a，得到 %v", strat, got)
		}
		p.Release("a")
	}

	// PickByUIDForModel / PickAndAcquireByUIDForModelRealm 也不得在 a 活跃时拉起 b。
	if got := p.PickByUIDForModel("b", "m1"); got != nil {
		t.Fatalf("a 活跃时 PickByUIDForModel(b) 应返回 nil，得到 %s", got.UID)
	}
	if got := p.PickAndAcquireByUIDForModelRealm("b", "m1", "cn"); got != nil {
		t.Fatalf("a 活跃时 PickAndAcquireByUIDForModelRealm(b) 应返回 nil，得到 %s", got.UID)
	}
	// Acquire(b) 同样被单账号互斥挡住。
	if p.Acquire("b") {
		p.Release("b")
		t.Fatal("a 活跃时 Acquire(b) 应失败")
	}
	// realm 不匹配在占槽前返回 nil，不得泄漏 a 的名额。
	if got := p.PickAndAcquireByUIDForModelRealm("a", "m1", "global"); got != nil {
		t.Fatalf("realm 不匹配应返回 nil，得到 %s", got.UID)
	}
	if got := p.InFlight("a"); got != 1 {
		t.Fatalf("realm 不匹配不应改动在途数，got=%d want=1", got)
	}
}

func TestSingleActiveCapAndSlotWait(t *testing.T) {
	withNoPickGap(t)
	p := New("")
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(2)
	p.Add(&auth.Auth{UID: "a", Domain: "www.codebuddy.cn"})
	p.Add(&auth.Auth{UID: "b", Domain: "www.codebuddy.cn"})

	first := p.PickAndAcquireForRealm(nil, "m1", "cn")
	if first == nil {
		t.Fatal("首个请求应选到账号")
	}
	second := p.PickAndAcquireForRealm(nil, "m1", "cn")
	if second == nil || second.UID != first.UID {
		t.Fatalf("第二个并发请求应复用 %s，得到 %v", first.UID, second)
	}
	// 活跃号已满 2 个名额：不得唤醒另一个号，且 SlotWait 应为 true。
	if third := p.PickAndAcquireForRealm(nil, "m1", "cn"); third != nil {
		t.Fatalf("活跃号占满时应返回 nil（不得拉起同域第二号），得到 %s", third.UID)
	}
	if !p.SlotWaitForRealmExcluding(nil, "m1", "cn") {
		t.Fatal("活跃号占满且有等待中的健康号时 SlotWaitForRealmExcluding 应为 true")
	}
	// 释放一个名额后应立刻恢复可复用（SlotWait=false）。
	p.Release(first.UID)
	if p.SlotWaitForRealmExcluding(nil, "m1", "cn") {
		t.Fatal("活跃号有空名额时 SlotWaitForRealmExcluding 应为 false")
	}
	third := p.PickAndAcquireForRealm(nil, "m1", "cn")
	if third == nil || third.UID != first.UID {
		t.Fatalf("释放一个名额后应继续复用 %s，得到 %v", first.UID, third)
	}
	p.Release(first.UID)
	p.Release(first.UID)
}

func TestSingleActiveRealmIndependence(t *testing.T) {
	withNoPickGap(t)
	p := New("")
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(2)
	p.SetMaxInFlightGlobal(2)
	p.Add(&auth.Auth{UID: "cn1", Domain: "www.codebuddy.cn"})
	p.Add(&auth.Auth{UID: "cn2", Domain: "www.codebuddy.cn"})
	p.Add(&auth.Auth{UID: "gl1", Domain: "www.workbuddy.ai"})
	p.Add(&auth.Auth{UID: "gl2", Domain: "www.workbuddy.ai"})

	cnA := p.PickAndAcquireForRealm(nil, "m1", "cn")
	glA := p.PickAndAcquireForRealm(nil, "m1", "global")
	if cnA == nil || glA == nil {
		t.Fatalf("CN 与 Global 应各自允许 1 个活跃号，cn=%v global=%v", cnA, glA)
	}
	if cnA.Realm() != "cn" || glA.Realm() != "global" {
		t.Fatalf("域不符: cn=%s global=%s", cnA.Realm(), glA.Realm())
	}
	otherCN := "cn2"
	if cnA.UID == "cn2" {
		otherCN = "cn1"
	}
	otherGL := "gl2"
	if glA.UID == "gl2" {
		otherGL = "gl1"
	}
	if p.Acquire(otherCN) {
		t.Fatalf("CN 已有活跃号 %s，不应允许再拉起 %s", cnA.UID, otherCN)
	}
	if p.Acquire(otherGL) {
		t.Fatalf("Global 已有活跃号 %s，不应允许再拉起 %s", glA.UID, otherGL)
	}
	p.Release(cnA.UID)
	p.Release(glA.UID)
}

func TestSingleActiveConcurrencyInvariant(t *testing.T) {
	withNoPickGap(t)
	p := New("")
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(3)
	p.SetMaxInFlightGlobal(3)
	cnUIDs := []string{"cn1", "cn2", "cn3", "cn4"}
	glUIDs := []string{"gl1", "gl2", "gl3"}
	for _, uid := range cnUIDs {
		p.Add(&auth.Auth{UID: uid, Domain: "www.codebuddy.cn"})
	}
	for _, uid := range glUIDs {
		p.Add(&auth.Auth{UID: uid, Domain: "www.workbuddy.ai"})
	}

	var stop atomic.Bool
	var maxCN, maxGL atomic.Int64
	var violation atomic.Bool
	check := func() {
		var acn, agl int64
		p.mu.RLock()
		for _, uid := range cnUIDs {
			if e, ok := p.byUID[uid]; ok && e.inFlight.Load() > 0 {
				acn++
			}
		}
		for _, uid := range glUIDs {
			if e, ok := p.byUID[uid]; ok && e.inFlight.Load() > 0 {
				agl++
			}
		}
		p.mu.RUnlock()
		if acn > 1 || agl > 1 {
			violation.Store(true)
		}
		for cur := maxCN.Load(); acn > cur && !maxCN.CompareAndSwap(cur, acn); cur = maxCN.Load() {
		}
		for cur := maxGL.Load(); agl > cur && !maxGL.CompareAndSwap(cur, agl); cur = maxGL.Load() {
		}
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for !stop.Load() {
			check()
		}
	}()

	const workers = 50
	var workerWG sync.WaitGroup
	for i := 0; i < workers; i++ {
		workerWG.Add(1)
		realm := "cn"
		if i%3 == 0 {
			realm = "global"
		}
		uid := cnUIDs[i%len(cnUIDs)]
		if realm == "global" {
			uid = glUIDs[i%len(glUIDs)]
		}
		go func(i int, realm, uid string) {
			defer workerWG.Done()
			for j := 0; j < 40; j++ {
				var gotUID string
				if j%4 == 0 {
					if p.Acquire(uid) {
						gotUID = uid
					}
				} else if a := p.PickAndAcquireForRealm(nil, "m1", realm); a != nil {
					gotUID = a.UID
				}
				if gotUID != "" {
					check()
					time.Sleep(50 * time.Microsecond)
					check()
					p.Release(gotUID)
				} else {
					time.Sleep(20 * time.Microsecond)
				}
			}
		}(i, realm, uid)
	}
	workerWG.Wait()
	stop.Store(true)
	wg.Wait()

	if violation.Load() || maxCN.Load() > 1 || maxGL.Load() > 1 {
		t.Fatalf("并发下同域活跃账号超过 1：maxCN=%d maxGL=%d", maxCN.Load(), maxGL.Load())
	}
}

func TestSingleActiveCoolingTriedAndExclusiveWaitForDrain(t *testing.T) {
	withNoPickGap(t)
	p := New("")
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(2)
	p.Add(&auth.Auth{UID: "a", Domain: "www.codebuddy.cn"})
	p.Add(&auth.Auth{UID: "b", Domain: "www.codebuddy.cn"})

	// 场景 1：a 在途中被标记模型冷却，b 健康；请求不得唤醒 b，也不得兜底选冷却的 a。
	if !p.Acquire("a") {
		t.Fatal("Acquire(a) 失败")
	}
	p.CooldownSoftForModel("a", time.Minute, time.Now().Add(time.Minute), "m1", "6004 limit")
	if got := p.PickAndAcquireForRealm(nil, "m1", "cn"); got != nil {
		t.Fatalf("a 冷却但仍在途、b 健康时应返回 nil 等待释放，得到 %s", got.UID)
	}
	if !p.SlotWaitForRealmExcluding(nil, "m1", "cn") {
		t.Fatal("a 仍在途、b 健康等待时 SlotWaitForRealmExcluding 应为 true")
	}
	if got := p.PickAndAcquireForRealm(map[string]bool{"a": true}, "m1", "cn"); got != nil {
		t.Fatalf("a 被 tried 排除但仍在途时应返回 nil，得到 %s", got.UID)
	}
	// 账号级冷却同样不得触发 pickEarliestExpiryLocked 捞回 a。
	p.Cooldown("a", CoolSoft, time.Minute, "test")
	if got := p.PickAndAcquireForRealm(nil, "m2", "cn"); got != nil {
		t.Fatalf("a 账号级冷却但仍在途、b 健康时应返回 nil（不走全冷却兜底），得到 %s", got.UID)
	}
	// 排干 a 后立刻切换到 b。
	p.Release("a")
	if p.SlotWaitForRealmExcluding(nil, "m1", "cn") {
		t.Fatal("a 排干后 b 可直接接单，SlotWaitForRealmExcluding 应为 false")
	}
	got := p.PickAndAcquireForRealm(nil, "m1", "cn")
	if got == nil || got.UID != "b" {
		t.Fatalf("a 排干后应切到 b，得到 %v", got)
	}
	p.Release("b")

	// 场景 2：exclusive 模型，a 为免费号且在途，b 为付费号健康；不得放行免费的 a。
	p2 := New("")
	p2.SetSingleActiveAccount(true)
	p2.SetMaxInFlight(2)
	p2.Add(&auth.Auth{UID: "free", Domain: "www.codebuddy.cn"})
	p2.Add(&auth.Auth{UID: "paid", Domain: "www.codebuddy.cn"})
	p2.SetExclusiveModels(
		func(realm, model string) bool { return model == "pro-only" },
		func(uid string) (bool, bool) { return uid == "paid", true },
	)
	if !p2.Acquire("free") {
		t.Fatal("Acquire(free) 失败")
	}
	if got := p2.PickAndAcquireForRealm(nil, "pro-only", "cn"); got != nil {
		t.Fatalf("paid 号仅被单账号互斥挡住时不应放行免费活跃号 free，得到 %s", got.UID)
	}
	if !p2.SlotWaitForRealmExcluding(nil, "pro-only", "cn") {
		t.Fatal("paid 号等待 free 释放时 SlotWaitForRealmExcluding 应为 true")
	}
	p2.Release("free")
	got = p2.PickAndAcquireForRealm(nil, "pro-only", "cn")
	if got == nil || got.UID != "paid" {
		t.Fatalf("free 释放后应选中 paid，得到 %v", got)
	}
	p2.Release("paid")
}

func TestSingleActiveNoPickAndBackgroundMethodsUnaffected(t *testing.T) {
	withNoPickGap(t)
	p := New("")
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(1)
	p.Add(&auth.Auth{UID: "a", Domain: "www.codebuddy.cn"})
	p.Add(&auth.Auth{UID: "b", Domain: "www.codebuddy.cn"})

	if !p.Acquire("a") {
		t.Fatal("Acquire(a) 失败")
	}
	defer p.Release("a")

	np := p.NoPickForRealm("m1", "cn", nil)
	if np.InFlightFull != 1 || np.SingleActive != 1 || np.Healthy != 0 {
		t.Fatalf("NoPick 拆解不符: %+v", np)
	}
	if s := np.String(); s == "" || !containsSubstr(s, "single_active=1") {
		t.Fatalf("NoPick.String 应包含 single_active=1: %s", s)
	}
	// 后台目录探测与 /healthz 依赖的方法不受 single_active_account 阻塞。
	if uids := p.AvailableUIDsForRealm("cn"); len(uids) != 1 || uids[0] != "b" {
		t.Fatalf("AvailableUIDsForRealm 应仍看到 b，得到 %v", uids)
	}
	if accts := p.RealmAuths("cn", 5); len(accts) != 1 || accts[0].UID != "b" {
		t.Fatalf("RealmAuths 应仍看到 b，得到 %v", accts)
	}
	if !p.ServableForRealm("cn") {
		t.Fatal("ServableForRealm 不应被 single_active_account 挡成 false")
	}
}

func TestSingleActiveHotEnableDrainsMultipleActiveAccounts(t *testing.T) {
	withNoPickGap(t)
	p := New("")
	p.SetMaxInFlight(2)
	p.Add(&auth.Auth{UID: "a", Domain: "www.codebuddy.cn"})
	p.Add(&auth.Auth{UID: "b", Domain: "www.codebuddy.cn"})

	// 关闭时允许两个号同时在途。
	if !p.Acquire("a") || !p.Acquire("b") {
		t.Fatal("关闭开关时应允许 a、b 同时在途")
	}
	// 热开启：已有 2 个号在途，新请求一律等待直到回落到 <=1。
	p.SetSingleActiveAccount(true)
	if got := p.PickAndAcquireForRealm(nil, "m1", "cn"); got != nil {
		t.Fatalf("热开启时有 2 个号在途，应先拒绝新请求，得到 %s", got.UID)
	}
	if p.Acquire("a") || p.Acquire("b") {
		t.Fatal("热开启时有 2 个号在途，Acquire 应拒绝")
	}
	if !p.SlotWaitForRealmExcluding(nil, "m1", "cn") {
		t.Fatal("热开启排干期间 SlotWaitForRealmExcluding 应为 true")
	}
	// 释放 b 后只剩 a 在途，立即恢复只允许复用 a。
	p.Release("b")
	got := p.PickAndAcquireForRealm(nil, "m1", "cn")
	if got == nil || got.UID != "a" {
		t.Fatalf("回落到仅 a 活跃后应复用 a，得到 %v", got)
	}
	p.Release("a")
	p.Release("a")
}

func containsSubstr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexStr(s, sub) >= 0)
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
