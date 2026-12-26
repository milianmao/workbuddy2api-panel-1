// Package deviceid 复刻 WorkBuddy 桌面端 5.13.2 的设备身份与设备上报标记。
//
// 为什么需要：5.13.2 起桌面端在两条路径上带设备身份头 —— POST /v2/plugin/auth/state
// 与 POST /v2/plugin/auth/sessions/report（main/server.js 的 device-report provider，
// 路径白名单 UJ = [/\/auth\/state$/, /\/auth-v2\/realms\/[^/]+\/signin\/[^/]+\/login$/,
// /\/auth\/sessions\/report$/]）。面板旧实现一条都不发，上游看到的是「一台没有身份的
// 机器」，与真机形态差一整族头。
//
// 语义逐条对齐 5.13.2 app.asar（main/connector-harness-marketplace.js）：
//
//	getStableDeviceId      <dir>/device-id + <dir>/device-id.machine 边车，跨机器拷贝
//	                       检测（copiedFromAnotherMachine），硬件 id 优先、否则 randomUUID，
//	                       wx 标志提交 + EEXIST 重读
//	getFriendlyDeviceName  WORKBUDDY_OHOS_DEVICE_NAME → scutil（darwin）→ os.hostname()
//	                       → unknown-device，去掉结尾 .local
//	readDeviceIdOverride   WORKBUDDY_DEVICE_ID（trim + 小写，^[a-z0-9-]{8,64}$）
//	resolveDeviceConfigDir 入参 → WORKBUDDY_CONFIG_DIR → ~/.workbuddy
//
// 本包只做「身份」，不碰网络；出站头由 ReportHeaders 组装（见 report.go）。
package deviceid

import (
	cryptorand "crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// 环境变量口径（与桌面端同名同义，面板与真机同机部署时共用同一份 device-id）。
const (
	// EnvDeviceID 设备 id 覆盖（桌面端 Vo）。trim + 小写后须匹配 overrideRe。
	EnvDeviceID = "WORKBUDDY_DEVICE_ID"
	// EnvConfigDir 配置目录覆盖（resolveDeviceConfigDir）。
	EnvConfigDir = "WORKBUDDY_CONFIG_DIR"
	// EnvDeviceName 设备名覆盖（OHOS 分支，桌面端优先读它）。
	EnvDeviceName = "WORKBUDDY_OHOS_DEVICE_NAME"
)

var (
	// overrideRe 对齐 Ho：覆盖值必须是 8–64 位的 [a-z0-9-]。
	overrideRe = regexp.MustCompile(`^[a-z0-9-]{8,64}$`)
	// uuidV4Re 对齐 Bo：判「这个 id 是不是本机随机生成的 v4 UUID」。
	// 只有非 v4 的 id 才会在「无边车、有硬件 id」时被判成外来拷贝。
	uuidV4Re = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	// machineUUIDRe 对齐 zo：从 reg query / ioreg 输出里捞 UUID。
	machineUUIDRe = regexp.MustCompile(`\w{8}-\w{4}-\w{4}-\w{4}-\w{12}`)
)

// Identity 一台机器的设备身份。
//
// 进程内记忆化（与桌面端 getStableDeviceId 的 Wo / getFriendlyDeviceName 的 Go 同口径）：
// 首次解析后不再读盘，重启进程才重新走一遍拷贝检测。零值可用 —— 配置目录按
// ConfigDir → WORKBUDDY_CONFIG_DIR → ~/.workbuddy 逐级回落。
type Identity struct {
	// ConfigDir 显式配置目录；空 → 环境变量 → ~/.workbuddy。
	ConfigDir string
	// HardwareID 硬件 id 读取器（测试注入点）；nil → 平台实现 hardwareMachineID()。
	HardwareID func() string

	mu     sync.Mutex
	static bool
	id     string
	name   string
}

// Static 构造固定不变的设备身份（按账号派生的虚拟设备用）。
// 返回的 Identity 永不读取环境变量、磁盘或宿主 hostname。
func Static(id, name string) *Identity {
	return &Identity{
		static: true,
		id:     strings.ToLower(strings.TrimSpace(id)),
		name:   stripLocalSuffix(strings.TrimSpace(name)),
	}
}

// defaultIdentity 进程级默认身份（loginsite / presence 共用，保证同一进程只上报一个设备）。
var defaultIdentity = &Identity{}

// Default 返回进程级默认身份。
func Default() *Identity { return defaultIdentity }

// SetDefaultConfigDir 设定默认身份的配置目录（面板指向 state 文件同目录，随状态一起持久化）。
//
// 必须在首次调用 Default().ID() / Name() / ReportHeaders() 之前设置：身份是记忆化的，
// 之后再改不会重新解析。cmd/server 在装配阶段调用。
func SetDefaultConfigDir(dir string) { defaultIdentity.ConfigDir = dir }

// ID 返回稳定设备 id（记忆化）。取不到（熵源失败且无硬件 id）时返回空串，
// 调用方据此**不发**设备头 —— 客户端同款 `if(!e) return`，伪造比缺失更显眼。
func (i *Identity) ID() string {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.static || i.id != "" {
		return i.id
	}
	i.id = i.resolveID()
	return i.id
}

// Name 返回友好设备名（记忆化）。
func (i *Identity) Name() string {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.static || i.name != "" {
		return i.name
	}
	i.name = resolveFriendlyName()
	return i.name
}

// configDir 对齐 resolveDeviceConfigDir：入参 → WORKBUDDY_CONFIG_DIR → ~/.workbuddy。
func (i *Identity) configDir() string {
	if d := strings.TrimSpace(i.ConfigDir); d != "" {
		return d
	}
	if d := strings.TrimSpace(os.Getenv(EnvConfigDir)); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		// 拿不到家目录（极少见）时落当前目录下的 .workbuddy，不猜绝对路径。
		return ".workbuddy"
	}
	return filepath.Join(home, ".workbuddy")
}

// hardware 读硬件 id（小写 + trim，对齐 `readHardwareMachineId()?.toLowerCase()`）。
func (i *Identity) hardware() string {
	var raw string
	if i.HardwareID != nil {
		raw = i.HardwareID()
	} else {
		raw = hardwareMachineID()
	}
	return strings.ToLower(strings.TrimSpace(raw))
}

// resolveID 对齐 getStableDeviceId 的完整判定链（已记忆化的调用不会走到这里）。
func (i *Identity) resolveID() string {
	if v := readDeviceIDOverride(); v != "" {
		return v
	}
	dir := i.configDir()
	path := filepath.Join(dir, "device-id")
	sidecar := path + ".machine"
	hw := i.hardware()
	onDisk := readTrimmedFile(path)
	side := readTrimmedFile(sidecar)

	if onDisk != "" && !copiedFromAnotherMachine(onDisk, side, hw) {
		// 桌面端 `i && !o && writeQuietly(r, i)`：硬件 id 已知而边车缺席时补记。
		if hw != "" && side == "" {
			writeQuietly(sidecar, hw)
		}
		return onDisk
	}

	fresh := hw
	if fresh == "" {
		fresh = newUUIDv4()
	}
	if fresh == "" {
		return "" // 硬件 id 与熵源都没有：不发设备头
	}
	var committed string
	if onDisk == "" {
		// wx 标志提交：并发进程同时首启时只有一个写成功，输的那个重读赢家。
		committed = commitFresh(path, fresh)
	} else {
		// 磁盘上的 id 被判成外来拷贝：覆盖写回（桌面端同时触发 onReset，本包无需回调）。
		writeQuietly(path, fresh)
		committed = fresh
	}
	if hw != "" && committed == fresh {
		writeQuietly(sidecar, hw)
	}
	return committed
}

// readDeviceIDOverride 对齐 readDeviceIdOverride：trim + 小写后须过 overrideRe。
func readDeviceIDOverride() string {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(EnvDeviceID)))
	if v != "" && overrideRe.MatchString(v) {
		return v
	}
	return ""
}

// copiedFromAnotherMachine 对齐同名函数：
//
//	有硬件 id：边车非空 → 边车 != 硬件 id；边车为空 → id != 硬件 id 且 id 不是 v4 UUID
//	无硬件 id：恒 false（判不了就不判，不误伤）
func copiedFromAnotherMachine(onDisk, sidecar, hw string) bool {
	if hw == "" {
		return false
	}
	if sidecar != "" {
		return sidecar != hw
	}
	return onDisk != hw && !uuidV4Re.MatchString(onDisk)
}

// readTrimmedFile 对齐 readTrimmed：读不到 / 空串 → ""；读到则 trim + 小写。
func readTrimmedFile(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(string(raw)))
}

// writeQuietly 对齐 writeQuietly：建目录 + 0600 写，失败不管（身份文件写不进去不该拖垮登录）。
func writeQuietly(path, content string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	_ = os.WriteFile(path, []byte(content), 0o600)
}

// commitFresh 对齐 commitFreshDeviceId：wx 标志写（EEXIST → 重读赢家），返回最终落盘值。
func commitFresh(path, content string) string {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return content
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		defer f.Close()
		if _, werr := f.WriteString(content); werr == nil {
			return content
		}
		return content
	}
	if !os.IsExist(err) {
		return content
	}
	if v := readTrimmedFile(path); v != "" {
		return v
	}
	return content
}

// newUUIDv4 生成 v4 UUID（crypto/rand）。熵源失败返回空串，不回落时间戳 ——
// 设备 id 是长期身份，弱随机比没有更糟。
func newUUIDv4() string {
	var b [16]byte
	if _, err := cryptorand.Read(b[:]); err != nil {
		return ""
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// resolveFriendlyName 对齐 getFriendlyDeviceName：
//
//	WORKBUDDY_OHOS_DEVICE_NAME（trim 非空即用）→ 平台名（darwin: scutil --get ComputerName）
//	→ os.Hostname() → unknown-device；每一级都过 stripLocalSuffix。
func resolveFriendlyName() string {
	if v := strings.TrimSpace(os.Getenv(EnvDeviceName)); v != "" {
		return stripLocalSuffix(v)
	}
	if v := strings.TrimSpace(platformDeviceName()); v != "" {
		return stripLocalSuffix(v)
	}
	if h, err := os.Hostname(); err == nil {
		if v := strings.TrimSpace(h); v != "" {
			if v = stripLocalSuffix(v); v != "" {
				return v
			}
		}
	}
	return "unknown-device"
}

// stripLocalSuffix 去掉结尾的 .local（大小写不敏感）。
func stripLocalSuffix(name string) string {
	if len(name) >= len(".local") && strings.EqualFold(name[len(name)-len(".local"):], ".local") {
		return name[:len(name)-len(".local")]
	}
	return name
}
