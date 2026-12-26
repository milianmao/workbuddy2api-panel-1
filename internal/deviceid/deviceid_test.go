// deviceid_test.go 钉住 5.13.2 设备身份与上报标记的判定链。
//
// 每条用例对应 app.asar 里一处会改变线上行为的分支（getStableDeviceId 的
// copiedFromAnotherMachine、commitFreshDeviceId 的 wx 提交、encodeDeviceNameHeader 的
// 64 码点截断、currentFingerprint 的 \x1f 拼接）。这些分支一旦走反，线上表现是
// 「设备 id 每次重启都变」或「设备名编码形态与真机不同」——都不是编译期能发现的东西。
package deviceid

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const (
	hwA = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	hwB = "11111111-2222-4333-8444-555555555555"
)

// v4UUID 一条合法的随机 v4 UUID（用于「无边车时不算外来拷贝」的正例）。
const v4UUID = "3f2a9c41-7b1e-4d0a-9c33-8a6f0b2d5e71"

// foreignID 另一台机器的硬件 id 形态，但**版本位与变体位刻意不合法**
// （第三段 3xxx、第四段 0xxx）—— copiedFromAnotherMachine 的 Bo 判据只认 v4，
// 这条必须落不进 v4 正则，才能测到「边车缺席 + 非 v4 ⇒ 判成外来拷贝」那条分支。
const foreignID = "99999999-8888-3777-0777-666666666666"

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读 %s: %v", path, err)
	}
	return strings.TrimSpace(string(raw))
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content+"\n"), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

var uuidV4Loose = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// TestFreshNoHardware 无硬件 id、无落盘：现造 v4 UUID 并落盘，跨 Identity 实例稳定。
func TestFreshNoHardware(t *testing.T) {
	dir := t.TempDir()
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return "" }}
	got := i.ID()
	if !uuidV4Loose.MatchString(got) {
		t.Fatalf("ID()=%q 不是 v4 UUID", got)
	}
	if onDisk := readFile(t, filepath.Join(dir, "device-id")); onDisk != got {
		t.Errorf("device-id 落盘值=%q want %q", onDisk, got)
	}
	// 边车不该存在（没有硬件 id 可记）。
	if _, err := os.Stat(filepath.Join(dir, "device-id.machine")); !os.IsNotExist(err) {
		t.Errorf("无硬件 id 时不应写 device-id.machine（stat err=%v）", err)
	}
	// 新实例（模拟重启）必须读到同一个 id，而不是又造一个。
	j := &Identity{ConfigDir: dir, HardwareID: func() string { return "" }}
	if again := j.ID(); again != got {
		t.Errorf("重启后 ID()=%q want %q（id 必须跨进程稳定）", again, got)
	}
}

// TestFreshWithHardware 有硬件 id、无落盘：直接采用硬件 id，并补记边车。
func TestFreshWithHardware(t *testing.T) {
	dir := t.TempDir()
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return strings.ToUpper(hwA) }}
	if got := i.ID(); got != hwA {
		t.Fatalf("ID()=%q want %q（硬件 id 小写归一）", got, hwA)
	}
	if onDisk := readFile(t, filepath.Join(dir, "device-id")); onDisk != hwA {
		t.Errorf("device-id=%q want %q", onDisk, hwA)
	}
	if side := readFile(t, filepath.Join(dir, "device-id.machine")); side != hwA {
		t.Errorf("device-id.machine=%q want %q", side, hwA)
	}
}

// TestKeepWhenSidecarMatches 边车与硬件 id 一致：原样保留磁盘 id（不重置）。
func TestKeepWhenSidecarMatches(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "device-id"), v4UUID)
	writeFile(t, filepath.Join(dir, "device-id.machine"), hwA)
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return hwA }}
	if got := i.ID(); got != v4UUID {
		t.Errorf("ID()=%q want %q（边车一致 ⇒ 保留）", got, v4UUID)
	}
}

// TestKeepV4WithoutSidecar 边车缺席、磁盘 id 是 v4 UUID：判不出「外来拷贝」，保留。
func TestKeepV4WithoutSidecar(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "device-id"), v4UUID)
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return hwA }}
	if got := i.ID(); got != v4UUID {
		t.Errorf("ID()=%q want %q（v4 UUID 不算外来拷贝）", got, v4UUID)
	}
	// 桌面端 `i && !o && writeQuietly(r, i)`：硬件 id 已知而边车缺席 → 补记。
	if side := readFile(t, filepath.Join(dir, "device-id.machine")); side != hwA {
		t.Errorf("device-id.machine=%q want %q（应补记硬件 id）", side, hwA)
	}
}

// TestResetWhenCopiedNoSidecar 边车缺席、磁盘 id 既非硬件 id 也非 v4：判成外来拷贝，
// 用硬件 id 覆盖，并补记边车。
func TestResetWhenCopiedNoSidecar(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "device-id"), foreignID) // 另一台机器的硬件 id（非 v4）
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return hwA }}
	if got := i.ID(); got != hwA {
		t.Fatalf("ID()=%q want %q（外来拷贝应重置为本机硬件 id）", got, hwA)
	}
	if onDisk := readFile(t, filepath.Join(dir, "device-id")); onDisk != hwA {
		t.Errorf("device-id=%q want %q（应覆盖写回）", onDisk, hwA)
	}
	if side := readFile(t, filepath.Join(dir, "device-id.machine")); side != hwA {
		t.Errorf("device-id.machine=%q want %q", side, hwA)
	}
}

// TestResetWhenSidecarMismatch 边车与本机硬件 id 不一致：判成外来拷贝，重置。
func TestResetWhenSidecarMismatch(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "device-id"), v4UUID)
	writeFile(t, filepath.Join(dir, "device-id.machine"), hwB)
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return hwA }}
	if got := i.ID(); got != hwA {
		t.Errorf("ID()=%q want %q（边车不匹配 ⇒ 重置）", got, hwA)
	}
}

// TestNoHardwareNeverResets 读不到硬件 id：copiedFromAnotherMachine 恒 false，
// 磁盘上是什么就用什么，绝不因为「判不了」而重置身份。
func TestNoHardwareNeverResets(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "device-id"), hwB)
	writeFile(t, filepath.Join(dir, "device-id.machine"), hwA)
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return "" }}
	if got := i.ID(); got != hwB {
		t.Errorf("ID()=%q want %q（无硬件 id ⇒ 不判拷贝）", got, hwB)
	}
}

// TestEnvOverride 环境变量覆盖优先，且不落盘（桌面端 readDeviceIdOverride 在最前面）。
func TestEnvOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvDeviceID, "  MY-DEVICE-0001  ")
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return hwA }}
	if got := i.ID(); got != "my-device-0001" {
		t.Fatalf("ID()=%q want my-device-0001（trim + 小写）", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "device-id")); !os.IsNotExist(err) {
		t.Error("环境变量覆盖时不应写 device-id")
	}
}

// TestEnvOverrideRejected 覆盖值不匹配 ^[a-z0-9-]{8,64}$ 时忽略（回落落盘/硬件 id）。
//
// 注意大小写**不是**拒绝理由：客户端先 toLowerCase 再过正则，`UPPER-CASE-ID` 会被
// 接受并归一成 `upper-case-id`（见 TestEnvOverride）。真正被拒的是长度不足、含空格、
// 含下划线/点这类字符集外的字符、以及超过 64 位。
func TestEnvOverrideRejected(t *testing.T) {
	for _, bad := range []string{"short", "has space 1234", "under_score_1234", "dot.separated.id", strings.Repeat("a", 65)} {
		t.Run(bad, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(EnvDeviceID, bad)
			i := &Identity{ConfigDir: dir, HardwareID: func() string { return hwA }}
			if got := i.ID(); got != hwA {
				t.Errorf("非法覆盖 %q 应被忽略，ID()=%q want %q", bad, got, hwA)
			}
		})
	}
}

// TestCommitFreshEEXIST wx 提交遇到已存在文件：重读赢家的值，不覆盖。
func TestCommitFreshEEXIST(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "device-id")
	writeFile(t, path, v4UUID)
	if got := commitFresh(path, hwA); got != v4UUID {
		t.Errorf("commitFresh EEXIST=%q want %q（应重读已存在值）", got, v4UUID)
	}
	if onDisk := readFile(t, path); onDisk != v4UUID {
		t.Errorf("device-id 被覆盖成 %q，wx 提交不该动已存在文件", onDisk)
	}
}

// TestFileMode0600 身份文件权限 0600（桌面端 mode:384）。
//
// Windows 上 os.WriteFile 的 perm 被 ACL 取代、读回来恒为 0666，无法断言 unix 位；
// 这里只保证「传给 OpenFile 的 mode 是 0600」（非 Windows 平台才会真生效）。
func TestFileMode0600(t *testing.T) {
	dir := t.TempDir()
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return "" }}
	_ = i.ID()
	fi, err := os.Stat(filepath.Join(dir, "device-id"))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if runtime.GOOS == "windows" {
		t.Logf("Windows 不支持 unix 权限位，读到 %o（ACL 取代），跳过断言", fi.Mode().Perm())
		return
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("device-id 权限=%o want 600", perm)
	}
}

// TestFriendlyName 设备名回落链：环境变量 → 主机名 → unknown-device，结尾 .local 去掉。
func TestFriendlyName(t *testing.T) {
	t.Run("env", func(t *testing.T) {
		t.Setenv(EnvDeviceName, "  My-Mac.local ")
		if got := (&Identity{}).Name(); got != "My-Mac" {
			t.Errorf("Name()=%q want My-Mac（trim + 去 .local）", got)
		}
	})
	t.Run("hostname", func(t *testing.T) {
		t.Setenv(EnvDeviceName, "")
		got := (&Identity{}).Name()
		if got == "" {
			t.Fatal("Name() 为空")
		}
		if strings.HasSuffix(strings.ToLower(got), ".local") {
			t.Errorf("Name()=%q 不应保留 .local 后缀", got)
		}
	})
}

func TestStripLocalSuffix(t *testing.T) {
	cases := map[string]string{
		"host":             "host",
		"host.local":       "host",
		"host.LOCAL":       "host",
		"host.Local":       "host",
		"host.local.local": "host.local",
		".local":           "",
		"local":            "local",
		"":                 "",
	}
	for in, want := range cases {
		if got := stripLocalSuffix(in); got != want {
			t.Errorf("stripLocalSuffix(%q)=%q want %q", in, got, want)
		}
	}
}

// TestReportHeaders 设备上报三头：两个 id 头同值，设备名编码，id 为空则整体缺席。
func TestReportHeaders(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvDeviceName, "我的 机器")
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return hwA }}
	h := i.ReportHeaders()
	if len(h) != 3 {
		t.Fatalf("ReportHeaders()=%v want 3 个头", h)
	}
	if h[HeaderDeviceID] != hwA || h[HeaderChannelDeviceID] != hwA {
		t.Errorf("两个 id 头应同值: %q / %q", h[HeaderDeviceID], h[HeaderChannelDeviceID])
	}
	// 中文按 UTF-8 逐字节 %XX，空格 %20（不是 '+'）。
	if got, want := h[HeaderDeviceName], "%E6%88%91%E7%9A%84%20%E6%9C%BA%E5%99%A8"; got != want {
		t.Errorf("X-Device-Name=%q want %q", got, want)
	}

	// 设备 id 为空 / 不是能写进 HTTP 头的值 → 三头整体缺席（客户端 `if(!e) return`）。
	// 用已记忆化的非法 id 直接构造（resolveID 只会产出合法 id，走不到这条）。
	blank := &Identity{}
	blank.id = "\x00"
	if got := blank.ReportHeaders(); got != nil {
		t.Errorf("非法设备 id 时应整体缺席，实际 %v", got)
	}
	// 设备名为空 → 只有两个 id 头，X-Device-Name 整体缺席（不写空头）。
	// 可达路径只有环境变量本身是 `.local`（stripLocalSuffix 后归零，与客户端同款）：
	// 主机名分支有 unknown-device 兜底，恒非空。
	t.Setenv(EnvDeviceName, ".local")
	noName := &Identity{ConfigDir: t.TempDir(), HardwareID: func() string { return hwA }}
	h2 := noName.ReportHeaders()
	if len(h2) != 2 {
		t.Fatalf("设备名为空时应只有 2 个头，实际 %v", h2)
	}
	if _, ok := h2[HeaderDeviceName]; ok {
		t.Errorf("设备名为空时不应出现 %s（真机整体缺席，不写空值）", HeaderDeviceName)
	}
}

// TestEncodeDeviceNameHeader 逐字节对齐 JS encodeURIComponent + 64 码点截断。
func TestEncodeDeviceNameHeader(t *testing.T) {
	if got := EncodeDeviceNameHeader("   "); got != "" {
		t.Errorf("空名应返回空串（该头整体缺席），实际 %q", got)
	}
	// 保留集：- _ . ! ~ * ' ( ) 与字母数字。
	if got, want := EncodeDeviceNameHeader("aZ09-_.!~*'()"), "aZ09-_.!~*'()"; got != want {
		t.Errorf("保留集被转义: %q want %q", got, want)
	}
	// 空格、斜杠、等号、& 必须转义（url.QueryEscape 会把空格变 '+'，PathEscape 不转义部分字符）。
	if got, want := EncodeDeviceNameHeader("a b/c=d&e"), "a%20b%2Fc%3Dd%26e"; got != want {
		t.Errorf("转义集不符: %q want %q", got, want)
	}
	// 64 码点截断（不是 64 字节）：65 个汉字只留 64 个，编码后 192 字节。
	long := strings.Repeat("机", 65)
	got := EncodeDeviceNameHeader(long)
	if n := strings.Count(got, "%E6%9C%BA"); n != 64 {
		t.Errorf("截断后汉字数=%d want 64（按码点截断）", n)
	}
}

// TestMarker 上报标记：首行精确相等才算报过；写是 tmp+rename；清除即删。
func TestMarker(t *testing.T) {
	dir := t.TempDir()
	m := Marker{Path: filepath.Join(dir, "sub", "u1.device-report")}

	if m.Has("fp") {
		t.Error("文件不存在时 Has 应为 false")
	}
	if err := m.Mark("fp"); err != nil {
		t.Fatalf("Mark: %v", err)
	}
	if !m.Has("fp") {
		t.Error("Mark 后 Has(fp) 应为 true")
	}
	if m.Has("fp2") {
		t.Error("指纹不等时 Has 应为 false")
	}
	// 写盘内容是「指纹 + 换行」，且不留 tmp 残片。
	if got := readFile(t, m.Path); got != "fp" {
		t.Errorf("标记内容=%q want fp", got)
	}
	entries, _ := os.ReadDir(filepath.Dir(m.Path))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("残留临时文件 %s", e.Name())
		}
	}
	// 多行文件只看首行（对齐 readMarker 的 split("\n")[0]）。
	writeFile(t, m.Path, "fp\nsecond-line")
	if !m.Has("fp") {
		t.Error("多行文件应只比对首行")
	}
	m.Clear()
	if m.Has("fp") {
		t.Error("Clear 后 Has 应为 false")
	}
	if err := m.Mark(""); err != nil {
		t.Errorf("空指纹 Mark 不该报错: %v", err)
	}
	if err := (Marker{}).Mark("x"); err == nil {
		t.Error("空路径 Mark 应报错")
	}
}

// TestFingerprint 指纹 = [deviceId, deviceName, uid, enterpriseId].join("\x1f")。
func TestFingerprint(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvDeviceName, "host")
	i := &Identity{ConfigDir: dir, HardwareID: func() string { return hwA }}
	got := i.Fingerprint(" uid-1 ", " ent-1 ")
	want := hwA + "\x1fhost\x1fuid-1\x1fent-1"
	if got != want {
		t.Errorf("Fingerprint()=%q want %q", got, want)
	}
	// 空成员落空串（不是被跳过）。
	if got, want := i.Fingerprint("", ""), hwA+"\x1fhost\x1f\x1f"; got != want {
		t.Errorf("空成员指纹=%q want %q", got, want)
	}
	// 设备 id 为空 → 空指纹（调用方据此不上报、不写标记）。
	blank := &Identity{}
	blank.id = "\x00"
	if got := blank.Fingerprint("u", "e"); got != "" {
		t.Errorf("非法设备 id 时指纹应为空，实际 %q", got)
	}
}

// TestIsReportPath 设备头只挂在白名单路径上（心跳路径**不**带）。
func TestIsReportPath(t *testing.T) {
	for _, p := range []string{
		"/v2/plugin/auth/state",
		"/v2/plugin/auth/sessions/report",
		"https://www.workbuddy.cn/v2/plugin/auth/state",
	} {
		if !IsReportPath(p) {
			t.Errorf("IsReportPath(%q)=false want true", p)
		}
	}
	for _, p := range []string{
		"/v2/plugin/auth/sessions/heartbeat",
		"/v2/plugin/auth/token",
		"/v2/plugin/auth/token/refresh",
		"/v2/chat/completions",
		"/v2/plugin/auth/state/extra",
	} {
		if IsReportPath(p) {
			t.Errorf("IsReportPath(%q)=true want false", p)
		}
	}
}

// TestStaticIdentity Static 身份不读取环境变量、磁盘或宿主 hostname。
func TestStaticIdentity(t *testing.T) {
	t.Setenv(EnvDeviceID, "env-override-id")
	t.Setenv(EnvDeviceName, "env-host")

	id := Static("AAAAAAAA-BBBB-4CCC-8DDD-EEEEEEEEEEEE", "DESKTOP-7K4M9QP.local")
	if got := id.ID(); got != "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee" {
		t.Fatalf("Static.ID()=%q", got)
	}
	if got := id.Name(); got != "DESKTOP-7K4M9QP" {
		t.Fatalf("Static.Name()=%q", got)
	}
	hdr := id.ReportHeaders()
	if hdr[HeaderDeviceID] != "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee" ||
		hdr[HeaderChannelDeviceID] != "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee" ||
		hdr[HeaderDeviceName] != "DESKTOP-7K4M9QP" {
		t.Fatalf("unexpected headers: %+v", hdr)
	}
	if got := id.Fingerprint("u-1", "e-1"); got != "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee\x1fDESKTOP-7K4M9QP\x1fu-1\x1fe-1" {
		t.Fatalf("unexpected fingerprint: %q", got)
	}
}
