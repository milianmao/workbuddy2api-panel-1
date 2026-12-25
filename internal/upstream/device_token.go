// device_token.go X-Device-Token 的文件兜底读取（与桌面端共用状态文件）。
//
// 容器内无桌面端 Turing Shield SDK，无法像 Python fork（xiaofan6ya/converter.py）那样
// 现取 token。这里提供另一条路径：宿主把桌面端生成的 device token 落 /app/data/device_token
// （或任意挂载路径），网关按 mtime 热读注入（5 分钟 TTL 兜底，<=4KB 放行）。
// 文件不存在、读取失败或超过 4KB 时优雅降级不注入，不影响主流程；超限打节流告警，
// 避免真令牌被静默吞掉。
package upstream

import (
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

var errDeviceTokenTooLarge = errors.New("device token file too large")

// deviceTokenFile 文件读取缓存 TTL。命中路径与 mtime/size 且未过期时复用缓存；
// 外部更新文件后（mtime 或 size 变化）立即热读，无需等满 5 分钟。
const deviceTokenFileTTL = 5 * time.Minute

// DeviceTokenFileMaxLen token 文件最大字节数。
// 新版桌面端 v3 设备令牌实测约 1166–1274 字节（5.13.2 日志常见 1242–1266B），
// 旧 1KB 上限会把真令牌全部静默丢弃；放宽到 4KB 兼顾后续扩容与防误挂载大文件。
const DeviceTokenFileMaxLen = 4096

const deviceTokenFileMaxLen = DeviceTokenFileMaxLen

// deviceTokenFileCache 缓存 device token 文件读取结果（path + mtime + size + 读取时刻）。
type deviceTokenFileCache struct {
	mu         sync.Mutex
	path       string
	token      string
	modTime    time.Time
	size       int64
	loaded     bool
	readAt     time.Time
	lastErr    error
	lastWarnAt time.Time
}

var dtFileCache = &deviceTokenFileCache{}

// readDeviceTokenFile 读取并缓存 device token 文件；mtime/size 变化立即热读，
// 无变化时 5 分钟内复用上次结果。返回空串表示无可用 token（文件未配置 / 读失败 /
// 内容过长 / 空白）。
func readDeviceTokenFile(path string) string {
	if path == "" {
		return ""
	}
	dtFileCache.mu.Lock()
	defer dtFileCache.mu.Unlock()

	info, err := os.Stat(path)
	if err != nil {
		dtFileCache.path = path
		dtFileCache.token = ""
		dtFileCache.modTime = time.Time{}
		dtFileCache.size = 0
		dtFileCache.loaded = false
		dtFileCache.lastErr = err
		dtFileCache.readAt = time.Now()
		return ""
	}
	if info.Size() > int64(deviceTokenFileMaxLen) {
		now := time.Now()
		dtFileCache.path = path
		dtFileCache.token = ""
		dtFileCache.modTime = time.Time{}
		dtFileCache.size = 0
		dtFileCache.loaded = false
		dtFileCache.lastErr = errDeviceTokenTooLarge
		dtFileCache.readAt = now
		if dtFileCache.lastWarnAt.IsZero() || now.Sub(dtFileCache.lastWarnAt) >= deviceTokenFileTTL {
			dtFileCache.lastWarnAt = now
			log.Printf("WARN: device_token: %s 大小 %dB 超过上限 %dB，已跳过注入", path, info.Size(), deviceTokenFileMaxLen)
		}
		return ""
	}
	if dtFileCache.loaded &&
		dtFileCache.path == path &&
		dtFileCache.modTime.Equal(info.ModTime()) &&
		dtFileCache.size == info.Size() &&
		time.Since(dtFileCache.readAt) < deviceTokenFileTTL {
		return dtFileCache.token
	}

	raw, err := os.ReadFile(path)
	now := time.Now()
	if err != nil || len(raw) > deviceTokenFileMaxLen {
		dtFileCache.path = path
		dtFileCache.token = ""
		dtFileCache.modTime = time.Time{}
		dtFileCache.size = 0
		dtFileCache.loaded = false
		if err != nil {
			dtFileCache.lastErr = err
		} else {
			dtFileCache.lastErr = errDeviceTokenTooLarge
		}
		dtFileCache.readAt = now
		return ""
	}
	tok := strings.TrimSpace(string(raw))
	dtFileCache.path = path
	dtFileCache.token = tok
	dtFileCache.modTime = info.ModTime()
	dtFileCache.size = info.Size()
	dtFileCache.loaded = true
	dtFileCache.lastErr = nil
	dtFileCache.readAt = now
	return tok
}

// readTrimmedFile 读文件并 trim 首尾空白，超过 maxLen 返回错误（拒绝过长内容）。
func readTrimmedFile(path string, maxLen int) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.Size() > int64(maxLen) {
		return "", errDeviceTokenTooLarge
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(raw) > maxLen {
		return "", errDeviceTokenTooLarge
	}
	return strings.TrimSpace(string(raw)), nil
}
