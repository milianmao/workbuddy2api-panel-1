package qimei

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// KAT 向量由 Python 参考实现 exports/workbuddy-risk/client/_ref_qimei36_gen.py
// 生成（work/qimei_kat2.json）。字节序、填充、字段序任何一处写错，这些都会红。

func mustDecode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("hex.DecodeString(%q): %v", s, err)
	}
	return b
}

func TestChaCha20Block(t *testing.T) {
	key := mustDecode(t, "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	nonce := mustDecode(t, "a3a244ef7fe5a465")
	got := chacha20Block(key, 7, nonce)
	want := "9ccdf9cea4233987d2ed58da750eefd4281505260b9024cd1d4cd854fb70d9b9" +
		"2eac25526d41fb19339687a521d65110a75b90077c4deefdb8977049761190df"
	if hex.EncodeToString(got[:]) != want {
		t.Errorf("chacha20Block = %x\nwant %s", got, want)
	}
}

func TestChaCha20XOR(t *testing.T) {
	key := mustDecode(t, "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	nonce16 := mustDecode(t, "0700000000000000a3a244ef7fe5a465")
	data := mustDecode(t, "000102030405060708090a0b0c0d0e0f")
	want := "9cccfbcda0263f80dae452d17903e1db"
	if got := hex.EncodeToString(chacha20XOR(data, key, nonce16)); got != want {
		t.Errorf("chacha20XOR = %s want %s", got, want)
	}
}

func TestSign(t *testing.T) {
	material := mustDecode(t, "316b79706d733137303030303030303030303030303131323233333434353536363737")
	want := "4c43851064490001e240b8870b890838cc56f20f356e6a1ef6b90000000000000000"
	if got := hex.EncodeToString(sign(material, 123456)); got != want {
		t.Errorf("sign = %s want %s", got, want)
	}
}

func TestAESCBC(t *testing.T) {
	key := mustDecode(t, "000102030405060708090a0b0c0d0e0f")
	iv := mustDecode(t, "101112131415161718191a1b1c1d1e1f")
	pt := mustDecode(t, "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f202122232425262728292a2b2c2d2e2f")
	want := "954f64f2e4e86e9eee82d20216684899a93b9ddb22e8ab104c61e728831d6d5a1f51afc19343249ef3b4495be12dc4f3"

	ct, err := aesCBCEncrypt(key, iv, pt)
	if err != nil {
		t.Fatalf("aesCBCEncrypt: %v", err)
	}
	if got := hex.EncodeToString(ct); got != want {
		t.Errorf("aesCBCEncrypt = %s want %s", got, want)
	}
	back, err := aesCBCDecrypt(key, iv, ct)
	if err != nil {
		t.Fatalf("aesCBCDecrypt: %v", err)
	}
	if !bytes.Equal(back, pt) {
		t.Errorf("aesCBCDecrypt 往返不一致: %x", back)
	}
	if _, err := aesCBCEncrypt(key, iv, pt[:15]); err == nil {
		t.Error("明文不是 16 的倍数应当报错")
	}
}

func TestRSAEncryptRaw(t *testing.T) {
	pad := bytes.Repeat([]byte{1}, rsaPadLen)
	data := mustDecode(t, "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	want := "8a414f24dc7d85aba9d387c5832680897b6d9e10a7b348116aa639e36f35cd30" +
		"7fc98f3aee0294fdef3287da36c49e8218d7b54fabf84d9d84154a9ffbfb8db8f" +
		"3e6c535fd67f81531b6ec3bbc2a432da0391df4b0b549d5b10af623536929c0be" +
		"d91ca54238479309ae6f0e65258c1a315a79ae67801e77c0de36f529618a0cfd6a" +
		"f18b15c94512941052bbe4a781f028c63a522ebb11e7ee82bde6a7fb91cac64bab" +
		"450e58a62702ba77454b0c199f4c68ef80eddedbc5a9d8209285c41157bbcaceaa" +
		"8d8f0e699882142f9a466a4d116112508d91ba01ea00efa4dd406cbe0368716e6f" +
		"bd4d4516813c591c49d5f2618c2a2babda13434a107e0cf687cf5f"

	got, err := snowflakeRSA.encryptRaw(data, pad)
	if err != nil {
		t.Fatalf("encryptRaw: %v", err)
	}
	if hex.EncodeToString(got) != want {
		t.Errorf("encryptRaw = %x\nwant %s", got, want)
	}
	if _, err := snowflakeRSA.encryptRaw(data, pad[:7]); err == nil {
		t.Error("填充不足 8 字节应当报错")
	}
	if _, err := snowflakeRSA.encryptRaw(data, pad[:220]); err == nil {
		t.Error("填充长度与模数不匹配应当报错")
	}
}

func TestPBPrimitives(t *testing.T) {
	cases := map[uint64]string{
		0: "00", 1: "01", 127: "7f", 128: "8001", 300: "ac02",
		2097151: "ffff7f", 2097152: "80808001", 4294967295: "ffffffff0f",
	}
	for v, want := range cases {
		if got := hex.EncodeToString(pbVarint(v)); got != want {
			t.Errorf("pbVarint(%d) = %s want %s", v, got, want)
		}
	}
	for _, tc := range []struct{ got, want string }{
		{hex.EncodeToString(pbStr(5, "abc")), "2a03616263"},
		{hex.EncodeToString(pbStr(42, "")), "d20200"},
		{hex.EncodeToString(pbInt(13, 1)), "6801"},
		{hex.EncodeToString(pbInt(49, 0)), "880300"},
		{hex.EncodeToString(pbInt(3, 300)), "18ac02"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %s want %s", tc.got, tc.want)
		}
	}
}

// pbField 必须越过响应尾部的非法 wire type 填充（0x0e），停在最后一个合法字段。
func TestPBFieldStopsAtInvalidWireType(t *testing.T) {
	in := mustDecode(t,
		"0a24616161616161616161616161616161616161616161616161616161616161616161616161"+
			"1a38626262626262626262626262626262626262626262626262626262626262626262626262626262626262626262626262"+
			"62626238050e0000")
	f := pbField(in)
	if got := string(f[1]); got != strings.Repeat("a", 36) {
		t.Errorf("field1 = %q", got)
	}
	if len(f[3]) != 56 {
		t.Errorf("field3 长度 = %d want 56", len(f[3]))
	}
}

// pad16 逐档对照：填充字节必须是合法 protobuf，且 need==0 也要补满 16。
func TestPad16(t *testing.T) {
	for n := 0; n <= 33; n++ {
		got := pad16(make([]byte, n))
		want := pad16KAT[n]
		if hex.EncodeToString(got) != want {
			t.Errorf("pad16(%d) = %x want %s", n, got, want)
		}
		if len(got) <= n || len(got)%16 != 0 {
			t.Errorf("pad16(%d) 长度 %d 不满足「补到 16 的倍数」", n, len(got))
		}
	}
}

// katProfile 是 KAT 报文所用的固定画像。
func katProfile() Profile {
	return Profile{
		MAC:       "3c7c3f000001",
		NICName:   "Intel(R) Ethernet Connection (7) I219-V",
		CPU:       "Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz",
		CPUID:     cpuID,
		Cores:     8,
		MemoryGB:  16,
		OS:        "Windows 11 Pro,level 26100",
		OSBuild:   "10.0.26100",
		DiskBrand: "Samsung SSD 970 EVO Plus 500GB",
		Serial:    "SSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSS",
		GUID:      "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	}
}

func TestBuildPB(t *testing.T) {
	want := "0ac1010801121b313730303030303030303030303330613131383166323632643334180322103057494e3037304a4c534836344945452a07352e312e342e32320c312e36302e333430302e33353a1a57696e646f77732031312050726f2c6c6576656c203236313030422041414141414141414141414141414141414141414141414141414141414141414a00522030303030303030303030303030303030303030303030303030303030303030305a0a4d61727669732e65786562056e65745f30680112bf02a2010c336337633366303030303031c20127496e74656c28522920436f726528544d292069372d3937303020435055204020332e303047487aca0110424645424642464630303039303645448202204141414141414141414141414141414141414141414141414141414141414141d20237496e74656c2852292045746865726e657420436f6e6e656374696f6e2028372920493231392d562c362c3363376333663030303030313b880300a80300b203157b22433a223a22305f53535353535353535f30227dba03267b2230223a2253616d73756e6720535344203937302045564f20506c7573203530304742227dc203227b53535353535353535353535353535353535353535353535353535353535353537dca0327433a237b53535353535353535353535353535353535353535353535353535353535353537d2330"

	got := buildPB(katProfile(), 1700000000000, "30a1181f262d34")
	if hex.EncodeToString(got) != want {
		t.Errorf("buildPB =\n%x\nwant\n%s", got, want)
	}
	if len(got) != 518 {
		t.Errorf("buildPB 长度 = %d want 518", len(got))
	}
}

// TestBuildBody 整条报文逐字节对照：字节流必须与 Python 参考实现完全一致，
// 包括 base64 里的 / 转义与 sn 段。
func TestBuildBody(t *testing.T) {
	key := mustDecode(t, "000102030405060708090a0b0c0d0e0f")
	iv := mustDecode(t, "101112131415161718191a1b1c1d1e1f")
	nonce := mustDecode(t, "0001020304050607")
	rsaPad := bytes.Repeat([]byte{1}, rsaPadLen)

	body, err := buildBody(katProfile(), 1700000000000, 123456, key, iv, nonce, rsaPad, "30a1181f262d34")
	if err != nil {
		t.Fatalf("buildBody: %v", err)
	}
	if len(body) != 1276 {
		t.Errorf("body 长度 = %d want 1276", len(body))
	}
	sum := sha256.Sum256(body)
	const wantSHA = "7bf083ffc80a256c02ee397d28ec8dec21a3721ffe7a4e58ce38b4bfef139ff1"
	if got := hex.EncodeToString(sum[:]); got != wantSHA {
		t.Errorf("body sha256 = %s want %s\nbody = %s", got, wantSHA, body)
	}
	if !bytes.Contains(body, []byte(`"sn":"4c4385103c2c0001e2400417eb33569aabf9569113a62fa814d20000000000000000"`)) {
		t.Errorf("sn 段与参考实现不一致:\n%s", body)
	}
	if !bytes.Contains(body, []byte(`\/`)) {
		t.Error("base64 里的 / 没有被转义成 \\/")
	}
}

// TestProfileForStable 同一 uid 必须恒得同一台设备，且画像自洽
// （CPU 型号与 CPUID 同代、OS build 与 snowflake 口径同源）。
func TestProfileForStable(t *testing.T) {
	const uid = "00000000-1111-4222-8333-444444444444"
	p1, p2 := ProfileFor(uid), ProfileFor(uid)
	if p1 != p2 {
		t.Errorf("同 uid 画像漂移:\n%+v\n%+v", p1, p2)
	}
	if len(p1.MAC) != 12 {
		t.Errorf("MAC 形状不对: %q", p1.MAC)
	}
	// MAC 的 OUI 必须与网卡名成对（池里配好的），否则是自相矛盾的画像。
	paired := false
	for _, n := range nics {
		if n.Name == p1.NICName && strings.HasPrefix(p1.MAC, n.OUI) {
			paired = true
		}
	}
	if !paired {
		t.Errorf("MAC %q 与网卡名 %q 不成对", p1.MAC, p1.NICName)
	}
	if p1.CPUID != cpuID {
		t.Errorf("CPUID = %q want %q", p1.CPUID, cpuID)
	}
	level := p1.OS[strings.LastIndex(p1.OS, "level ")+len("level "):]
	if p1.OSBuild != "10.0."+level {
		t.Errorf("OSBuild %q 与 OS %q 不同源", p1.OSBuild, p1.OS)
	}
	if p1.Cores < 4 || p1.MemoryGB < 8 {
		t.Errorf("核数/内存不合理: %d/%d", p1.Cores, p1.MemoryGB)
	}
	if len(p1.Serial) != 32 || len(p1.GUID) != 32 {
		t.Errorf("Serial/GUID 长度不对: %d/%d", len(p1.Serial), len(p1.GUID))
	}
	// MachineID 必须是带横线的 v4 UUID（真机 MachineGuid 的形状），且与 snowflake
	// 的 GUID 是两个不同的值 —— 真机上它们不相等，复用同一个反而是破绽。
	if !machineUUIDRe.MatchString(p1.MachineID) {
		t.Errorf("MachineID %q 不是 8-4-4-4-12 的 v4 UUID 形状", p1.MachineID)
	}
	if strings.ReplaceAll(p1.MachineID, "-", "") == strings.ToLower(p1.GUID) {
		t.Errorf("MachineID 与 snowflake GUID 撞成同一个值: %s", p1.MachineID)
	}
	deviceNameRe := regexp.MustCompile(`^DESKTOP-[A-Z0-9]{7}$`)
	if !deviceNameRe.MatchString(p1.DeviceName) {
		t.Errorf("DeviceName %q 不符合 DESKTOP-XXXXXXX 形状", p1.DeviceName)
	}

	// 不同 uid 必须给出不同设备（否则两个号共用一台机器，比 hash 更显眼）。
	seen := map[string]string{}
	seenMachine := map[string]string{}
	seenName := map[string]string{}
	for _, u := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		p := ProfileFor(u)
		if prev, dup := seen[p.MAC]; dup {
			t.Errorf("uid %s 与 %s 撞到同一 MAC %s", u, prev, p.MAC)
		}
		seen[p.MAC] = u
		if prev, dup := seenMachine[p.MachineID]; dup {
			t.Errorf("uid %s 与 %s 撞到同一 MachineID %s", u, prev, p.MachineID)
		}
		seenMachine[p.MachineID] = u
		if prev, dup := seenName[p.DeviceName]; dup {
			t.Errorf("uid %s 与 %s 撞到同一 DeviceName %s", u, prev, p.DeviceName)
		}
		seenName[p.DeviceName] = u
	}
}

// TestCheckQ36 占位值（appKey 不在白名单）必须在源头拦掉。
func TestCheckQ36(t *testing.T) {
	good := "3bcb619b2f13fa2853d527d8300016b1ac19"
	ticket := strings.Repeat("0123456789abcdef", 3) + "01234567" // 56 位
	q, err := checkQ36(map[int][]byte{1: []byte(good), 3: []byte(ticket)})
	if err != nil || q != good {
		t.Fatalf("checkQ36 正常样本: q=%q err=%v", q, err)
	}
	if _, err := checkQ36(map[int][]byte{1: []byte("short"), 3: []byte(ticket)}); err == nil {
		t.Error("长度不是 36 应当报错")
	}
	if _, err := checkQ36(map[int][]byte{1: []byte(strings.Repeat("a", 36)), 3: []byte(ticket)}); err == nil {
		t.Error("前缀退化应当报错")
	}
	if _, err := checkQ36(map[int][]byte{1: []byte(good)}); err == nil {
		t.Error("缺 56 位 ticket 应当报错")
	}
	if _, err := checkQ36(map[int][]byte{1: []byte(strings.ToUpper(good)), 3: []byte(ticket)}); err == nil {
		t.Error("大写十六进制应当报错（协议要求小写）")
	}
	if _, err := checkQ36(map[int][]byte{1: []byte(good), 3: []byte(strings.Repeat("z", 56))}); err == nil {
		t.Error("ticket 不是十六进制应当报错")
	}
}

const mintedSample = "3bcb619b2f13fa2853d527d8300016b1ac19"

// TestStoreRoundTrip 落盘 → 换进程读回来必须同值；坏文件与串号文件当作没有。
func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	const uid = "u-1"

	s := NewStore(dir)
	s.mintFn = func(context.Context, string) (string, error) { return mintedSample, nil }
	if _, err := s.Mint(t.Context(), uid); err != nil {
		t.Fatalf("Mint: %v", err)
	}
	if got := s.Get(uid); got != mintedSample {
		t.Errorf("Get = %q want %q", got, mintedSample)
	}

	// 新 Store 读同一目录：磁盘命中，不该再签发。
	s2 := NewStore(dir)
	called := false
	s2.mintFn = func(context.Context, string) (string, error) { called = true; return "", nil }
	if got := s2.Get(uid); got != mintedSample {
		t.Errorf("跨进程 Get = %q want %q", got, mintedSample)
	}
	if called {
		t.Error("磁盘已命中却重新签发了")
	}

	// 坏 JSON → 当作没有，而不是把坏值发出去。
	path := s2.path(uid)
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	s3 := NewStore(dir)
	s3.mintFn = func(context.Context, string) (string, error) { return "", errors.New("offline") }
	if got := s3.Get(uid); got != "" {
		t.Errorf("坏文件读出了 %q，应当当作没有", got)
	}

	// 串号：文件里存的不是这个 uid 的，也不能用。
	rec, err := json.Marshal(record{UID: "someone-else", Qimei36: mintedSample})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, rec, 0o600); err != nil {
		t.Fatal(err)
	}
	s4 := NewStore(dir)
	s4.mintFn = func(context.Context, string) (string, error) { return "", errors.New("offline") }
	if got := s4.Get(uid); got != "" {
		t.Errorf("串号文件读出了 %q", got)
	}
}

// TestMintRejectsBadValue 签发实现返回非 36 位十六进制时必须报错，不能落盘。
func TestMintRejectsBadValue(t *testing.T) {
	s := NewStore(t.TempDir())
	s.mintFn = func(context.Context, string) (string, error) { return "nope", nil }
	if _, err := s.Mint(t.Context(), "u-bad"); err == nil {
		t.Fatal("非 36 位十六进制应当报错")
	}
	if got := s.Get("u-bad"); got != "" {
		t.Errorf("坏值进了缓存: %q", got)
	}
}

// TestGetNeverBlocks 未命中时 Get 必须立刻返回空串，把签发留给后台。
func TestGetNeverBlocks(t *testing.T) {
	s := NewStore(t.TempDir())
	release := make(chan struct{})
	s.mintFn = func(context.Context, string) (string, error) {
		<-release
		return mintedSample, nil
	}
	done := make(chan string, 1)
	go func() { done <- s.Get("u-slow") }()
	select {
	case got := <-done:
		if got != "" {
			t.Errorf("未命中 Get = %q want 空串", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Get 被签发阻塞了")
	}
	close(release)
}

// TestGetDedupesInflight 同一 uid 并发未命中只该签发一次。
func TestGetDedupesInflight(t *testing.T) {
	s := NewStore(t.TempDir())
	release := make(chan struct{})
	var calls int
	var mu sync.Mutex
	s.mintFn = func(context.Context, string) (string, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		<-release
		return mintedSample, nil
	}
	for i := 0; i < 5; i++ {
		if got := s.Get("u-race"); got != "" {
			t.Fatalf("未命中 Get = %q", got)
		}
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if s.Get("u-race") == mintedSample {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Errorf("签发次数 = %d want 1", calls)
	}
}

// TestStoreSetDoerAndPrimeBounded 验证 SetDoer 路由调用、LoadCached 不触发签发、
// PrimeContext 并发不超过上限且取消 ctx 可立即中止。
func TestStoreSetDoerAndPrimeBounded(t *testing.T) {
	dir := t.TempDir()
	// 预置一个已缓存的账号，确保 LoadCached 仅读盘不发网。
	seed := NewStore(dir)
	if err := seed.Seed("u-cached", mintedSample); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	s := NewStore(dir)
	var doerCalls atomic.Int32
	s.SetDoer(func(uid string, req *http.Request) (*http.Response, error) {
		doerCalls.Add(1)
		return nil, errors.New("proxy-intercepted:" + uid)
	})
	s.LoadCached("u-cached", "u-missing")
	if got := s.Get("u-cached"); got != mintedSample {
		t.Fatalf("LoadCached 未加载缓存值: got=%q", got)
	}
	if _, err := s.Mint(t.Context(), "u-proxy"); err == nil || !strings.Contains(err.Error(), "proxy-intercepted:u-proxy") {
		t.Fatalf("SetDoer 未生效: err=%v", err)
	}
	if doerCalls.Load() != 1 {
		t.Fatalf("doer 调用次数=%d want 1", doerCalls.Load())
	}

	// 验证 PrimeContext 并发上限为 2，且取消后不再领取新任务。
	p := NewStore(t.TempDir())
	p.PrimeConcurrency = 2
	p.PrimeDelay = 0
	var active, maxActive atomic.Int32
	var started atomic.Int32
	release := make(chan struct{})
	p.mintFn = func(ctx context.Context, uid string) (string, error) {
		cur := active.Add(1)
		for {
			prev := maxActive.Load()
			if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
				break
			}
		}
		defer active.Add(-1)
		started.Add(1)
		select {
		case <-release:
			return mintedSample, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	p.PrimeContext(ctx, "u1", "u2", "u3", "u4", "u5", "u1")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && started.Load() < 2 {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(25 * time.Millisecond)
	if got := maxActive.Load(); got != 2 {
		close(release)
		cancel()
		t.Fatalf("PrimeContext 最大并发=%d want 2", got)
	}
	cancel()
	close(release)
	time.Sleep(25 * time.Millisecond)
	if got := started.Load(); got > 2 {
		t.Fatalf("ctx 取消后仍启动了新任务: started=%d", got)
	}
}
