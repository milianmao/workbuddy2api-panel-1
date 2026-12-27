package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/session"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

func newRealmBlockingUpstream(t *testing.T, fn func(r *http.Request) (int, string, bool)) *upstream.Client {
	t.Helper()
	return &upstream.Client{
		HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			status, body, isStream := fn(r)
			ct := "application/json"
			if isStream {
				ct = "text/event-stream"
			}
			return &http.Response{
				StatusCode: status,
				Header:     http.Header{"Content-Type": []string{ct}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		})},
		ChatBaseCN:        "https://cn.example",
		BillingBaseCN:     "https://cn.example",
		ChatBaseGlobal:    "https://gl.example",
		BillingBaseGlobal: "https://gl.example",
		GlobalEnabled:     true,
	}
}

func TestSingleActiveServerChatConcurrencyAndRealmIsolation(t *testing.T) {
	oldCap := busyWaitCap
	busyWaitCap = 2 * time.Second
	t.Cleanup(func() { busyWaitCap = oldCap })
	oldGlobal := auth.GlobalEnabled()
	auth.SetGlobalEnabled(true)
	t.Cleanup(func() { auth.SetGlobalEnabled(oldGlobal) })

	p := testPoolWith(
		&auth.Auth{UID: "cn1", AccessToken: "at-cn1", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
		&auth.Auth{UID: "cn2", AccessToken: "at-cn2", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
		&auth.Auth{UID: "gl1", AccessToken: "at-gl1", Domain: "www.workbuddy.ai", ExpiresAt: 9999999999},
		&auth.Auth{UID: "gl2", AccessToken: "at-gl2", Domain: "www.workbuddy.ai", ExpiresAt: 9999999999},
	)
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(2)
	p.SetMaxInFlightGlobal(2)

	var mu sync.Mutex
	activeCN := map[string]int{}
	activeGL := map[string]int{}
	var maxDistinctCN, maxDistinctGL int
	var maxReuseCN int

	twoCNStarted := make(chan struct{})
	releaseCN := make(chan struct{})
	var cnStartedCount atomic.Int32
	glStarted := make(chan struct{}, 1)
	releaseGL := make(chan struct{})

	up := newRealmBlockingUpstream(t, func(r *http.Request) (int, string, bool) {
		authz := r.Header.Get("Authorization")
		isGL := strings.Contains(r.URL.Host, "gl.example")
		mu.Lock()
		if isGL {
			activeGL[authz]++
			if len(activeGL) > maxDistinctGL {
				maxDistinctGL = len(activeGL)
			}
		} else {
			activeCN[authz]++
			if len(activeCN) > maxDistinctCN {
				maxDistinctCN = len(activeCN)
			}
			if activeCN[authz] > maxReuseCN {
				maxReuseCN = activeCN[authz]
			}
		}
		mu.Unlock()
		defer func() {
			mu.Lock()
			if isGL {
				activeGL[authz]--
				if activeGL[authz] == 0 {
					delete(activeGL, authz)
				}
			} else {
				activeCN[authz]--
				if activeCN[authz] == 0 {
					delete(activeCN, authz)
				}
			}
			mu.Unlock()
		}()

		if isGL {
			select {
			case glStarted <- struct{}{}:
			default:
			}
			<-releaseGL
		} else {
			if cnStartedCount.Add(1) == 2 {
				close(twoCNStarted)
			}
			<-releaseCN
		}
		return 200, sseOK, true
	})

	h := NewHandler(Config{Pool: p, Upstream: up, GlobalEnabled: true})

	var wg sync.WaitGroup
	codes := make([]int, 4)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			rec := doChatReq(t, h, `{"model":"cn:glm-5.2","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
			codes[idx] = rec.Code
		}(i)
	}
	<-twoCNStarted

	// Global 并发运行应不受 CN 活跃影响。
	wg.Add(1)
	go func() {
		defer wg.Done()
		rec := doChatReq(t, h, `{"model":"global:glm-5.2","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
		codes[3] = rec.Code
	}()
	<-glStarted

	// 第 3 个 CN 请求到来时，活跃 CN 号已满（2/2）：应等待而非唤醒另一 CN 号。
	wg.Add(1)
	go func() {
		defer wg.Done()
		rec := doChatReq(t, h, `{"model":"cn:glm-5.2","stream":true,"messages":[{"role":"user","content":"hi3"}]}`)
		codes[2] = rec.Code
	}()
	time.Sleep(120 * time.Millisecond)
	close(releaseCN)
	close(releaseGL)
	wg.Wait()

	for i, code := range codes {
		if code != 200 {
			t.Fatalf("req[%d] code=%d want 200", i, code)
		}
	}
	if maxDistinctCN != 1 || maxDistinctGL != 1 {
		t.Fatalf("同域活跃账号超过 1：maxDistinctCN=%d maxDistinctGL=%d", maxDistinctCN, maxDistinctGL)
	}
	if maxReuseCN < 2 {
		t.Fatalf("CN 两个并发请求应复用同一活跃号，maxReuseCN=%d", maxReuseCN)
	}
}

func TestSingleActiveServerPoolBusyHintOnTimeout(t *testing.T) {
	oldCap := busyWaitCap
	busyWaitCap = 120 * time.Millisecond
	t.Cleanup(func() { busyWaitCap = oldCap })

	p := testPoolWith(
		&auth.Auth{UID: "cn1", AccessToken: "at-cn1", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
		&auth.Auth{UID: "cn2", AccessToken: "at-cn2", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
	)
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(1)
	if !p.Acquire("cn1") {
		t.Fatal("Acquire(cn1) 失败")
	}
	defer p.Release("cn1")

	up := newFakeUpstream(t, func(string) (int, string, bool) { return 200, sseOK, true })
	h := NewHandler(Config{Pool: p, Upstream: up, GlobalEnabled: true})
	rec := doChatReq(t, h, `{"model":"cn:glm-5.2","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if rec.Code != 429 {
		t.Fatalf("超时应回 429 pool_busy，得到 %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "pool_busy") || !strings.Contains(body, "single_active=1") {
		t.Fatalf("429 body 应包含 pool_busy 与 single_active=1：%s", body)
	}
}

func TestSingleActiveStickyReusesActiveAccount(t *testing.T) {
	p := testPoolWith(
		&auth.Auth{UID: "cn1", AccessToken: "at-cn1", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
		&auth.Auth{UID: "cn2", AccessToken: "at-cn2", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
	)
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(2)

	sess := session.New(session.Config{
		TTL: 30 * time.Minute,
		AvailableForModel: func(model string) []string {
			r, b := ResolveModel(model)
			return p.WeightedAvailableUIDsForModelRealm(b, r)
		},
	})
	sess.Bind("conv-b", "cn2")

	if !p.Acquire("cn1") {
		t.Fatal("Acquire(cn1) 失败")
	}
	defer p.Release("cn1")

	var hit string
	up := newFakeUpstream(t, func(authz string) (int, string, bool) {
		hit = authz
		return 200, sseOK, true
	})
	h := NewHandler(Config{Pool: p, Upstream: up, Session: sess})
	req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"cn:glm-5.2","stream":true,"user":"conv-b","messages":[{"role":"user","content":"hi"}]}`))
	req.Header.Set("X-Session-Id", "conv-b")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	if hit != "Bearer at-cn1" {
		t.Fatalf("粘性绑定 cn2 的请求应复用当前活跃号 cn1，实际命中 %q", hit)
	}
}

func TestSingleActiveNonChatSearchSharesLockAndReleases(t *testing.T) {
	oldCap := busyWaitCap
	busyWaitCap = 1 * time.Second
	t.Cleanup(func() { busyWaitCap = oldCap })

	p := testPoolWith(
		&auth.Auth{UID: "cn1", AccessToken: "at-cn1", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
		&auth.Auth{UID: "cn2", AccessToken: "at-cn2", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
	)
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(2)
	if !p.Acquire("cn1") {
		t.Fatal("Acquire(cn1) 失败")
	}

	var auths []string
	var failNext atomic.Bool
	up := newRealmBlockingUpstream(t, func(r *http.Request) (int, string, bool) {
		auths = append(auths, r.Header.Get("Authorization"))
		if failNext.Load() {
			return 502, `bad gateway`, false
		}
		return 200, searchOKBody, false
	})
	h := NewHandler(Config{Pool: p, Upstream: up, GlobalEnabled: true})

	// 成功路径：复用活跃 cn1，完成后释放只剩外部持有的 1。
	req := httptest.NewRequest("POST", "/v1/search", strings.NewReader(`{"query":"test"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("search code=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(auths) != 1 || auths[0] != "Bearer at-cn1" {
		t.Fatalf("search 应复用活跃 cn1，实际 %v", auths)
	}
	if got := p.InFlight("cn1"); got != 1 {
		t.Fatalf("search 成功后应释放名额（剩外部占的 1），got=%d", got)
	}

	// 失败路径：同样复用 cn1 且释放名额。
	failNext.Store(true)
	req2 := httptest.NewRequest("POST", "/v1/search", strings.NewReader(`{"query":"test"}`))
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code == 200 {
		t.Fatal("预期上游 502 失败")
	}
	if got := p.InFlight("cn1"); got != 1 {
		t.Fatalf("search 失败后应释放名额（剩外部占的 1），got=%d", got)
	}
	p.Release("cn1")
}

func TestSingleActiveFailureDrainsBeforeRotate(t *testing.T) {
	oldCap := busyWaitCap
	busyWaitCap = 120 * time.Millisecond
	t.Cleanup(func() { busyWaitCap = oldCap })

	// 场景 A：A 还有另一条请求在途中，当前请求在 A 上失败时不得唤醒 B（等待超时回 429 pool_busy）。
	p := testPoolWith(
		&auth.Auth{UID: "cn1", AccessToken: "at-cn1", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
		&auth.Auth{UID: "cn2", AccessToken: "at-cn2", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
	)
	p.SetSingleActiveAccount(true)
	p.SetMaxInFlight(2)
	if !p.Acquire("cn1") {
		t.Fatal("Acquire(cn1) 失败")
	}
	var hits []string
	var mu sync.Mutex
	up := newFakeUpstream(t, func(authz string) (int, string, bool) {
		mu.Lock()
		hits = append(hits, authz)
		mu.Unlock()
		return 502, `bad gateway`, false
	})
	h := NewHandler(Config{Pool: p, Upstream: up, GlobalEnabled: true})
	rec := doChatReq(t, h, `{"model":"cn:glm-5.2","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	p.Release("cn1")
	if rec.Code != 429 || !strings.Contains(rec.Body.String(), "pool_busy") {
		t.Fatalf("另一请求仍在 cn1 上时失败不应切 cn2，应等超时回 429 pool_busy，得到 %d: %s", rec.Code, rec.Body.String())
	}
	for _, hAuth := range hits {
		if hAuth == "Bearer at-cn2" {
			t.Fatalf("cn1 仍在途时不应拉起 cn2，hits=%v", hits)
		}
	}

	// 场景 B：唯一请求在 cn1 上失败并释放名额后，应立刻切到 cn2 并成功。
	hits = nil
	up2 := newFakeUpstream(t, func(authz string) (int, string, bool) {
		mu.Lock()
		hits = append(hits, authz)
		mu.Unlock()
		if authz == "Bearer at-cn1" {
			return 502, `bad gateway`, false
		}
		return 200, sseOK, true
	})
	p2 := testPoolWith(
		&auth.Auth{UID: "cn1", AccessToken: "at-cn1", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
		&auth.Auth{UID: "cn2", AccessToken: "at-cn2", Domain: "www.codebuddy.cn", ExpiresAt: 9999999999},
	)
	p2.SetSingleActiveAccount(true)
	p2.SetMaxInFlight(2)
	h2 := NewHandler(Config{Pool: p2, Upstream: up2})
	rec2 := doChatReq(t, h2, `{"model":"cn:glm-5.2","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if rec2.Code != 200 {
		t.Fatalf("唯一请求失败释放后应立刻轮转另一号成功，得到 %d: %s (hits=%v)", rec2.Code, rec2.Body.String(), hits)
	}
	if len(hits) != 2 {
		t.Fatalf("预期先失败一次再换号成功一次，实际 hits=%v", hits)
	}
}
