// report.go 设备上报头与上报标记（对齐 5.13.2 main/server.js 的 device-report provider
// 与 main/connector-harness-marketplace.js 的 marker helpers）。
package deviceid

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 设备上报头（main/server.js：zJ / BJ / VJ / HJ）。
const (
	HeaderDeviceID        = "X-Device-Id"
	HeaderChannelDeviceID = "X-Channel-Device-Id"
	HeaderDeviceName      = "X-Device-Name"

	// deviceNameMaxCodePoints 对齐 HJ：设备名按**码点**截到 64（Array.from(t).slice(0,64)）。
	deviceNameMaxCodePoints = 64
)

// ReportPaths 需要带设备身份头的上游路径（对齐 UJ 白名单中本面板实际会走的两条）。
//
//	/auth/state              登录第一步（面板加号 / cmd/login url）
//	/auth/sessions/report    会话存在链的设备上报
//
// 桌面端白名单里还有 /auth-v2/realms/{realm}/signin/{x}/login —— 面板不走那条链
// （登录走 /v2/plugin/auth/state），故不在此列。
// **心跳路径 /auth/sessions/heartbeat 不在白名单里**，真机不发设备头，发了就是多一个。
var ReportPaths = []string{
	"/v2/plugin/auth/state",
	"/v2/plugin/auth/sessions/report",
}

// IsReportPath 报告该 path 是否需要设备身份头。
func IsReportPath(path string) bool {
	for _, p := range ReportPaths {
		if strings.HasSuffix(path, p) {
			return true
		}
	}
	return false
}

// ReportHeaders 组装设备身份头。设备 id 取不到时返回 nil（调用方据此**一个头都不发**，
// 对齐 `if(!e) return` —— 伪造比缺失更容易被判成非客户端）。
//
// 返回的三个头：X-Device-Id 与 X-Channel-Device-Id 同值，X-Device-Name 为设备名经
// encodeURIComponent 后的结果（设备名为空时该头整体缺席）。
func (i *Identity) ReportHeaders() map[string]string {
	id := sanitizeHeaderValue(i.ID())
	if id == "" {
		return nil
	}
	h := map[string]string{
		HeaderDeviceID:        id,
		HeaderChannelDeviceID: id,
	}
	if n := EncodeDeviceNameHeader(i.Name()); n != "" {
		h[HeaderDeviceName] = n
	}
	return h
}

// EncodeDeviceNameHeader 对齐 encodeDeviceNameHeader：trim → 空则不出头 → 取前 64 码点
// → encodeURIComponent。
func EncodeDeviceNameHeader(name string) string {
	t := strings.TrimSpace(name)
	if t == "" {
		return ""
	}
	r := []rune(t)
	if len(r) > deviceNameMaxCodePoints {
		r = r[:deviceNameMaxCodePoints]
	}
	return encodeURIComponent(string(r))
}

// encodeURIComponent 逐字节对齐 JS 的 encodeURIComponent：
// 保留 A-Z a-z 0-9 - _ . ! ~ * ' ( )，其余每个 UTF-8 字节写 %XX（大写十六进制）。
//
// 不用 url.QueryEscape（空格变 '+'、且不转义部分子分隔符），也不用 url.PathEscape
// （转义集不同）—— 设备名里出现空格或中文时两者线上形态与真机不一致。
func encodeURIComponent(s string) string {
	const keep = "-_.!~*'()"
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			b.WriteByte(c)
		case strings.IndexByte(keep, c) >= 0:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// sanitizeHeaderValue 保证设备 id 能安全写进 HTTP 头：trim 后只要含非可见 ASCII
// 就整串丢弃（返回空串，调用方不发头）。
//
// 客户端不做这一步（Node 的 http 也会拒绝非法头值），这里提前拦掉是为了不让
// 「一个畸形 device-id 文件」把整条登录/上报请求打成传输层错误。
func sanitizeHeaderValue(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	for i := 0; i < len(v); i++ {
		if v[i] < 0x21 || v[i] > 0x7E {
			return ""
		}
	}
	return v
}

// Marker 设备上报标记（对齐 resolveDeviceReportMarkerPath + readMarker/mark/clear）。
//
// 语义：首次上报成功后把指纹写进单行文本文件，之后 has() 命中就跳过上报 —— 上游按
// 「这台机器报过没有」计一次，而不是每条心跳都报一遍。纯文本，**不能**用 safefile.Read
// （它默认按 json.Valid 校验）。
type Marker struct {
	// Path 标记文件路径；空则 resolve 在调用时 panic（装配期必须给）。
	Path string
}

// readMarker 对齐 readMarker：读首行并 trim，读不到返回空串。
func (m Marker) read() string {
	raw, err := os.ReadFile(m.Path)
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(raw), "\n")
	return strings.TrimSpace(line)
}

// Has 对齐 hasDeviceReported：首行与指纹完全相等才算报过。
func (m Marker) Has(fingerprint string) bool {
	return m.read() == fingerprint
}

// Mark 对齐 markDeviceReported：mkdir -p → 写 `<path>.<pid>.tmp`（0600）→ rename 覆盖。
// rename 是原子的，半截文件不会被读成「已上报」。
func (m Marker) Mark(fingerprint string) error {
	if m.Path == "" {
		return fmt.Errorf("deviceid: marker path 未设置")
	}
	if err := os.MkdirAll(filepath.Dir(m.Path), 0o700); err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.%d.tmp", m.Path, os.Getpid())
	if err := os.WriteFile(tmp, []byte(fingerprint+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, m.Path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// Clear 对齐 clearDeviceReported：删除标记（登录态彻底消失 / 账号身份变更时调用）。
func (m Marker) Clear() {
	if m.Path == "" {
		return
	}
	_ = os.Remove(m.Path)
}

// Fingerprint 对齐 currentFingerprint：
// `[deviceId, deviceName, uid, enterpriseId].join("\x1f")`，四个成员逐个 trim，
// 空值落空串。分隔符是**字面 0x1F 控制字节**（不是空串）。
//
// 设备 id 取不到（或不是能写进 HTTP 头的值）→ 返回空串（调用方据此不上报，也不写标记），
// 与 ReportHeaders 的缺席条件同源。
func (i *Identity) Fingerprint(uid, enterpriseID string) string {
	id := sanitizeHeaderValue(i.ID())
	if id == "" {
		return ""
	}
	return strings.Join([]string{
		id,
		strings.TrimSpace(i.Name()),
		strings.TrimSpace(uid),
		strings.TrimSpace(enterpriseID),
	}, "\x1f")
}
