package qimei

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// 报文常量。appVer/sdk/exe 是 snowflake 侧校验的客户端版本口径，与 5.13.2 客户端
// 实际带的 qimei SDK 版本对齐；改这几个值等于换一台机器的客户端版本，签发结果会变。
const (
	// AppKey 5.13.2 cli/product.json 的 config.qimei36AppKey.win32。
	AppKey = "0WIN070JLSH64IEE"

	endpoint = "https://snowflake.qq.com/ola/v2"

	sdkVersion = "5.1.4.2"
	appVersion = "1.60.3400.35"
	exeName    = "Marvis.exe"
	netType    = "net_0"

	// userAgent 官方 SDK 走的就是这个 UA；换成面板自己的 UA 是白送的特征。
	userAgent = "Firefox/89.0 Windows"

	// rsaPadLen = 模数字节数(256) - 载荷(32) - 3。
	rsaPadLen = 221
)

var (
	innerKey = mustHex("FF802003F67F55BE8B535A97B01B459D")
	innerIV  = mustHex("B8221969C27A8019D533B139ADE71BCC")

	// machineUUIDRe 上报口径 machineId 的形状：8-4-4-4-12 带横线、小写、v4。
	// 桌面端 machine-uuid.js 用 `\w{8}-\w{4}-\w{4}-\w{4}-\w{12}` 从 reg query 输出里
	// 捞值，真机 MachineGuid 实测为 v4（version 位 4、variant 位 9）。
	machineUUIDRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

	// snowflakeRSA 2048 位公钥，只用来加密 key||iv 这 32 字节对称材料。
	snowflakeRSA = rsaKey{
		n: mustBig("a4b12972c88703f3c4e0c2a5ed64bbaf5d518a3872b661101fc8da6379ca86fab" +
			"f282dbdc84a49540bbefdab11a7d9a9a3108089a4f12729d564cc396a6c1edb87d" +
			"fd046aefcc2c271f1bd8c5abc7e9d0b2705e62ad26ec216b6855aface15b5f90d6" +
			"1f1fdd3f61bbe40c653471a909c86359a3a83635fc04402b684ccd2faea01f823a8" +
			"b29a56805c4e71087392370cece6b444efab49a6ad5ac801acab295445c53187c74" +
			"be6b00fca865d9cb23956a20cdbd780b7cf79c25eaca08e15dba3c11de2b20b4411" +
			"ef32c91af2526d456607488bc7beb76dcba745c30c1e8b0a8c7b0d62ca9918d0e4a" +
			"ff947bf87992c0d2c0364c3ac9352e2ed61ca0c6369ce53"),
		e: big.NewInt(65537),
		k: 256,
	}
)

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic("qimei: 内部常量不是合法 hex: " + s)
	}
	return b
}

func mustBig(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 16)
	if !ok {
		panic("qimei: 内部常量不是合法十六进制大数")
	}
	return n
}

// Profile 一台虚拟设备的画像。**按 uid 确定性派生**（见 ProfileFor）：
// 同一账号永远是同一台机器，签发失败重试、进程重启、缓存丢失都不会让设备漂移。
//
// 画像同时喂给三处：snowflake 签发报文、/v2/report 的 osVersion / cpuModel /
// cpuCores / memorySize、以及 /v2/report 的 machineId。三处同源是有意的 —— 设备侧写
// 互相矛盾（qimei 说 i7-9700、上报说 i5-11320H、machineId 又是另一台机器的）是比
// 缺字段更好认的破绽。
type Profile struct {
	MAC       string // 12 位小写十六进制
	NICName   string
	CPU       string
	CPUID     string
	Cores     int
	MemoryGB  int
	OS        string // snowflake 口径：「Windows 11 Pro,level 26100」
	OSBuild   string // 上报口径：「10.0.26100」
	DiskBrand string
	Serial    string // 32 位十六进制
	GUID      string // 32 位大写十六进制，snowflake field 8/32
	// MachineID 上报口径的机器 UUID（8-4-4-4-12 带横线，小写，v4 形状）。
	// 桌面端取的是 OS 的 MachineGuid（machine-uuid.js 的 winUuid），与 snowflake
	// 的 GUID 是两个不同的值 —— 真机上它们不相等，这里 likewise 不复用 GUID。
	MachineID string
	// DeviceName Windows 默认风格机器名（DESKTOP-XXXXXXX），与 MachineID 同源按 uid
	// 确定性派生，供存在链设备上报头 X-Device-Name 使用，避免暴露容器随机 hostname。
	DeviceName string
}

// 网卡 OUI 与适配器名成对出现，避免「Intel 的 MAC 配 Realtek 的网卡名」这种自相矛盾。
var nics = [...]struct{ OUI, Name string }{
	{"3c7c3f", "Intel(R) Ethernet Connection (7) I219-V"},
	{"8c1645", "Intel(R) I211 Gigabit Network Connection"},
	{"a4bb6d", "Intel(R) Ethernet Connection (12) I219-V"},
	{"94652d", "Intel(R) Ethernet Connection I219-LM"},
	{"6805ca", "Intel(R) Ethernet Connection (2) I219-V"},
	{"00e04c", "Realtek PCIe GbE Family Controller"},
	{"001d0f", "Realtek PCIe GbE Family Controller"},
	{"04d4c4", "Realtek PCIe GbE Family Controller"},
	{"2c56dc", "Intel(R) I211 Gigabit Network Connection"},
	{"1c1b0d", "Realtek PCIe GbE Family Controller"},
	{"b42e99", "Intel(R) Ethernet Connection (2) I219-V"},
	{"4ccc6a", "Realtek PCIe GbE Family Controller"},
	{"18dbf2", "Intel(R) Ethernet Connection (7) I219-LM"},
	{"b083fe", "Intel(R) Ethernet Connection (11) I219-LM"},
	{"3cd92b", "Realtek PCIe GbE Family Controller"},
}

// 9 代 Coffee Lake Refresh：这几个型号的 CPUID 都是 000906ED，换型号名不需要动
// CPUID，也就不会出现「型号与 CPUID 对不上」的新破绽。核数按型号实际规格给。
var cpus = [...]struct {
	Model string
	Cores int
}{
	{"Intel(R) Core(TM) i7-9700 CPU @ 3.00GHz", 8},
	{"Intel(R) Core(TM) i7-9700F CPU @ 3.00GHz", 8},
	{"Intel(R) Core(TM) i7-9700K CPU @ 3.60GHz", 8},
	{"Intel(R) Core(TM) i9-9900 CPU @ 3.10GHz", 8},
	{"Intel(R) Core(TM) i9-9900K CPU @ 3.60GHz", 8},
	{"Intel(R) Core(TM) i5-9400F CPU @ 2.90GHz", 6},
}

const cpuID = "BFEBFBFF000906ED"

var osProfiles = [...]string{
	"Windows 11 Enterprise,level 22631",
	"Windows 11 Pro,level 22631",
	"Windows 11 Pro,level 26100",
	"Windows 10 Pro,level 19045",
	"Windows 10 Enterprise,level 19045",
}

var diskBrands = [...]string{
	"Samsung SSD 970 EVO Plus 500GB",
	"Samsung SSD 860 EVO 250GB",
	"WDC WD10EZEX-08WN4A0",
	"ST1000DM010-2EP102",
	"Kingston SA400S37240G",
	"CT500MX500SSD1",
	"TOSHIBA HDWD110",
}

var memorySizes = [...]int{8, 16, 16, 32}

// ProfileFor 由 uid 派生一台稳定的虚拟设备。纯函数，不读盘、不联网。
func ProfileFor(uid string) Profile {
	sum := sha256.Sum256([]byte("qimei-profile:" + uid))
	at := func(i int) uint32 { return binary.LittleEndian.Uint32(sum[4*i:]) }

	nic := nics[at(0)%uint32(len(nics))]
	cpu := cpus[at(1)%uint32(len(cpus))]
	os := osProfiles[at(2)%uint32(len(osProfiles))]
	disk := diskBrands[at(3)%uint32(len(diskBrands))]
	level := os[strings.LastIndex(os, "level ")+len("level "):]

	guidSum := sha256.Sum256([]byte("qimei-guid:" + uid))
	return Profile{
		MAC:       fmt.Sprintf("%s%06x", nic.OUI, at(4)&0xffffff),
		NICName:   nic.Name,
		CPU:       cpu.Model,
		CPUID:     cpuID,
		Cores:     cpu.Cores,
		MemoryGB:  memorySizes[at(5)%uint32(len(memorySizes))],
		OS:        os,
		OSBuild:   "10.0." + level,
		DiskBrand: disk,
		Serial:     hex.EncodeToString(sum[16:32]),
		GUID:       strings.ToUpper(hex.EncodeToString(guidSum[:16])),
		MachineID:  machineUUIDFor(uid),
		DeviceName: deviceNameFor(uid),
	}
}

// deviceNameFor 由 uid 派生标准 Windows 10/11 默认机器名（DESKTOP-XXXXXXX）。
// 确定性派生保证一号一名、容器重建不漂移。
func deviceNameFor(uid string) string {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	sum := sha256.Sum256([]byte("device-name:" + uid))
	var buf [7]byte
	for i := range buf {
		buf[i] = alphabet[int(sum[i])%len(alphabet)]
	}
	return "DESKTOP-" + string(buf[:])
}

// machineUUIDFor 由 uid 派生一枚 **v4 形状** 的机器 UUID（8-4-4-4-12，小写）。
//
// 为什么不是随机：随机的话同一账号每次重启换一台机器，比 hash 更像脚本。派生保证
// 「一号一机、长期不变」，与 MachineGuid 的语义（装系统时生成一次，之后恒定）一致。
//
// 为什么必须是 v4 形状：真机 MachineGuid 是 v4（version nibble 4、variant 8/9/a/b），
// 指纹库按这个形状统计分布；随手 hex 出来的 36 位串连版本位都不对，一眼假。
func machineUUIDFor(uid string) string {
	sum := sha256.Sum256([]byte("machine-uuid:" + uid))
	var b [16]byte
	copy(b[:], sum[:16])
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// buildPB 拼设备档案 protobuf。rand8 是 field 2 的随机后缀（16 位十六进制），
// 每次请求都换；其余字段全由 p 决定。
func buildPB(p Profile, tmMs int64, rand8 string) []byte {
	var h, d []byte
	h = append(h, pbInt(1, 1)...)
	h = append(h, pbStr(2, fmt.Sprintf("%d%s", tmMs, rand8))...)
	h = append(h, pbInt(3, 3)...)
	h = append(h, pbStr(4, AppKey)...)
	h = append(h, pbStr(5, sdkVersion)...)
	h = append(h, pbStr(6, appVersion)...)
	h = append(h, pbStr(7, p.OS)...)
	h = append(h, pbStr(8, p.GUID)...)
	h = append(h, pbStr(9, "")...)
	h = append(h, pbStr(10, strings.Repeat("0", 32))...)
	h = append(h, pbStr(11, exeName)...)
	h = append(h, pbStr(12, netType)...)
	h = append(h, pbInt(13, 1)...)

	d = append(d, pbStr(20, p.MAC)...)
	d = append(d, pbStr(24, p.CPU)...)
	d = append(d, pbStr(25, p.CPUID)...)
	d = append(d, pbStr(32, p.GUID)...)
	d = append(d, pbStr(42, fmt.Sprintf("%s,6,%s;", p.NICName, p.MAC))...)
	d = append(d, pbInt(49, 0)...)
	d = append(d, pbInt(53, 0)...)
	d = append(d, pbStr(54, fmt.Sprintf(`{"C:":"0_%s_0"}`, p.Serial[:8]))...)
	d = append(d, pbStr(55, fmt.Sprintf(`{"0":"%s"}`, p.DiskBrand))...)
	d = append(d, pbStr(56, "{"+p.Serial+"}")...)
	d = append(d, pbStr(57, "C:#{"+p.Serial+"}#0")...)

	out := pbStr(1, string(h))
	return append(out, pbStr(2, string(d))...)
}

// buildBody 把设备档案包成 /ola/v2 的请求体（latin-1 字节流，不是 UTF-8）。
//
// 两层 AES：内层用写死的 INNER_KEY/IV 加密 pad16 后的 protobuf，外层用每次随机
// 的 key/iv 加密「内层密文 + PKCS#7 填充」，外层 key||iv 再用 RSA 装进 ky。
// 返回值里的 ky / pms 已经按字节转义，可直接当请求体发出去。
//
// rand8 是 protobuf field 2 的随机后缀：真实请求每次都换，KAT 里固定成常量才能
// 逐字节比对整条报文。
func buildBody(p Profile, tmMs int64, fracUs uint32, key, iv, nonce, rsaPad []byte, rand8 string) ([]byte, error) {
	pb := pad16(buildPB(p, tmMs, rand8))

	innerCipher, err := aesCBCEncrypt(innerKey, innerIV, pb)
	if err != nil {
		return nil, err
	}
	inner := append([]byte{0x03, 0x00, 0x00, 0x00, 0x01}, innerCipher...)

	pad := 16 - len(inner)%16
	padded := bytes.Repeat([]byte{byte(pad)}, pad)
	outer, err := aesCBCEncrypt(key, iv, append(inner, padded...))
	if err != nil {
		return nil, err
	}

	kyRaw, err := snowflakeRSA.encryptRaw(append(append([]byte{}, key...), iv...), rsaPad)
	if err != nil {
		return nil, err
	}
	ky := []byte(base64.StdEncoding.EncodeToString(kyRaw))
	pms := []byte(base64.StdEncoding.EncodeToString(outer))

	tm := fmt.Sprintf("%d", tmMs)
	nn := hex.EncodeToString(nonce)

	material := append([]byte("1"), ky...)
	material = append(material, pms...)
	material = append(material, tm...)
	material = append(material, nn...)
	sn := sign(material, fracUs)

	ext := []byte(`{"app_key":` + string(escJSON([]byte(AppKey))) + `}`)

	var body []byte
	body = append(body, `{"cpt":"1","ext":`...)
	body = append(body, escJSON(ext)...)
	body = append(body, `,"ky":"`...)
	body = append(body, escMore(ky)...)
	body = append(body, `","nn":"`...)
	body = append(body, nn...)
	body = append(body, `","pms":"`...)
	body = append(body, escMore(pms)...)
	body = append(body, `","sn":"`...)
	body = append(body, hex.EncodeToString(sn)...)
	body = append(body, `","tm":"`...)
	body = append(body, tm...)
	body = append(body, `"}`...)
	return body, nil
}

// escJSON 给字节串套引号并转义。
func escJSON(b []byte) []byte {
	out := make([]byte, 0, len(b)+2)
	out = append(out, '"')
	out = append(out, escMore(b)...)
	return append(out, '"')
}

// escMore 按字节转义，每个输入字节对应一个 ≤0xFF 的输出字节。
//
// 整条报文按 latin-1 语义构造：若把结果当 UTF-8 编出去，≥0x80 的字节会被拆成两个
// 字节，报文就悄悄变了，服务端只会回 -17，很难看出是这里的问题。
func escMore(b []byte) []byte {
	const hexDigits = "0123456789abcdef"
	out := make([]byte, 0, len(b)+8)
	for _, c := range b {
		switch {
		case c == '"' || c == '\\':
			out = append(out, '\\', c)
		case c == '/':
			out = append(out, '\\', '/')
		case c < 0x20:
			out = append(out, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xf])
		default:
			out = append(out, c)
		}
	}
	return out
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("qimei: 熵源不可用: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// mint 向 snowflake 申请一枚 qimei36。hc 为 nil 时用默认 client。
func mint(ctx context.Context, p Profile, hc *http.Client) (string, error) {
	if hc == nil {
		hc = http.DefaultClient
	}
	return mintWithDo(ctx, p, hc.Do)
}

// mintWithDo 通过可注入的请求执行器向 snowflake 申请一枚 qimei36（支持按账号走代理池）。
func mintWithDo(ctx context.Context, p Profile, do func(*http.Request) (*http.Response, error)) (string, error) {
	key := make([]byte, 16)
	iv := make([]byte, 16)
	nonce := make([]byte, 8)
	rsaPad := make([]byte, rsaPadLen)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	// PKCS#1 v1.5 填充字节必须全非零。
	if _, err := rand.Read(rsaPad); err != nil {
		return "", err
	}
	for i, b := range rsaPad {
		rsaPad[i] = b%255 + 1
	}

	now := time.Now()
	body, err := buildBody(p, now.UnixMilli(), uint32(now.Nanosecond()/1000), key, iv, nonce, rsaPad, randHex(8))
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Connection", "close")

	if do == nil {
		do = http.DefaultClient.Do
	}
	resp, err := do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("snowflake HTTP %d: %s", resp.StatusCode, clip(raw, 200))
	}

	var out struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("snowflake 响应不是 JSON: %w（%s）", err, clip(raw, 200))
	}
	if out.Code != 0 {
		return "", fmt.Errorf("snowflake code=%d %s", out.Code, out.Msg)
	}
	cipherText, err := base64.StdEncoding.DecodeString(out.Data)
	if err != nil {
		return "", fmt.Errorf("snowflake data 不是 base64: %w", err)
	}
	plain, err := aesCBCDecrypt(key, iv, cipherText)
	if err != nil {
		return "", err
	}
	return checkQ36(pbField(plain))
}

var (
	q36Re    = len36Hex
	ticketRe = len56Hex
)

// checkQ36 确认拿到的是真指纹而不是占位值。
//
// appKey 不在白名单时 code 仍是 0，但 field 1 是占位值、且没有 field 3 的 56 位
// ticket。占位值一旦落库，之后请求全 403 且很难定位，所以在源头拦掉。
func checkQ36(fields map[int][]byte) (string, error) {
	q := string(fields[1])
	if !q36Re(q) {
		return "", fmt.Errorf("响应 field 1 不是 36 位十六进制 qimei36: %q", clip([]byte(q), 64))
	}
	seen := map[byte]bool{}
	for i := 0; i < 24; i++ {
		seen[q[i]] = true
	}
	if len(seen) < 3 {
		return "", fmt.Errorf("qimei36 前缀退化，疑似占位值: %s", q)
	}
	if t := string(fields[3]); !ticketRe(t) {
		return "", fmt.Errorf("响应缺少 56 位 ticket，疑似占位值（appKey 可能不在白名单）: %s", q)
	}
	return q, nil
}

func len36Hex(s string) bool { return isLowerHex(s, 36) }
func len56Hex(s string) bool { return isLowerHex(s, 56) }

func isLowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func clip(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "…"
}
