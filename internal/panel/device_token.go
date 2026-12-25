// device_token.go 设备风控令牌（X-Device-Token）管理接口。
//
// 用于远程 Docker 部署形态：宿主机（Windows / macOS 桌面端侧）通过 Turing SDK
// 定时签发 v3 令牌后，携带网关 Bearer api_key 推送至 POST /panel/api/device_token，
// 原子写入 upstream.device_token_file，触发 upstream 侧按 mtime 即时热读。
// GET 仅返回元数据与短前缀，绝不回显完整令牌。
package panel

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/safefile"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

const deviceTokenBodyLimit = 16 << 10

func (p *Panel) deviceTokenFilePath() string {
	if p.cfg.Upstream == nil {
		return ""
	}
	return strings.TrimSpace(p.cfg.Upstream.DeviceTokenFile)
}

func tokenPrefix(tok string) string {
	if len(tok) <= 8 {
		return tok
	}
	return tok[:8]
}

func hasControlByte(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// deviceTokenStatus GET /panel/api/device_token：查询当前 device_token_file 状态。
func (p *Panel) deviceTokenStatus(w http.ResponseWriter, r *http.Request) {
	path := p.deviceTokenFilePath()
	resp := map[string]any{
		"configured": path != "",
		"path":       path,
		"present":    false,
		"length":     0,
		"prefix":     "",
		"updated_at": "",
		"error":      "",
	}
	if path == "" {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		if !os.IsNotExist(err) {
			resp["error"] = err.Error()
		}
		writeJSON(w, http.StatusOK, resp)
		return
	}
	resp["updated_at"] = info.ModTime().UTC().Format(time.RFC3339)
	if info.Size() > int64(upstream.DeviceTokenFileMaxLen) {
		resp["error"] = "device token file too large"
		writeJSON(w, http.StatusOK, resp)
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		resp["error"] = err.Error()
		writeJSON(w, http.StatusOK, resp)
		return
	}
	tok := strings.TrimSpace(string(raw))
	if tok == "" {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	resp["present"] = true
	resp["length"] = len(tok)
	resp["prefix"] = tokenPrefix(tok)
	writeJSON(w, http.StatusOK, resp)
}

// deviceTokenUpdate POST /panel/api/device_token：校验并原子写入 device_token_file。
func (p *Panel) deviceTokenUpdate(w http.ResponseWriter, r *http.Request) {
	path := p.deviceTokenFilePath()
	if path == "" {
		writeErr(w, http.StatusBadRequest, "upstream.device_token_file is not configured")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, deviceTokenBodyLimit+1))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "failed to read request body")
		return
	}
	if len(raw) > deviceTokenBodyLimit {
		writeErr(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	var body struct {
		DeviceToken string `json:"device_token"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	tok := strings.TrimSpace(body.DeviceToken)
	if tok == "" {
		writeErr(w, http.StatusBadRequest, "device_token is empty")
		return
	}
	if len(tok) > upstream.DeviceTokenFileMaxLen {
		writeErr(w, http.StatusBadRequest, "device_token exceeds 4096 bytes")
		return
	}
	if hasControlByte(tok) {
		writeErr(w, http.StatusBadRequest, "device_token contains control characters")
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to prepare device_token directory: "+err.Error())
		return
	}
	if err := safefile.Write(path, []byte(tok+"\n"), 0o600); err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to write device_token file: "+err.Error())
		return
	}
	info, err := os.Stat(path)
	updatedAt := ""
	if err == nil {
		updatedAt = info.ModTime().UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"length":     len(tok),
		"prefix":     tokenPrefix(tok),
		"updated_at": updatedAt,
	})
}
