// device_token.go 外部设备令牌（X-Device-Token）面板 API：内存推送 / 状态 / 清除 / 刷新。
//
// 路由（均受面板 Bearer api_key 与跨站写闸保护，语义见 internal/upstream/device_token.go）：
//
//	PUT    /panel/api/device_token                    全局推送 {"token","ttl_seconds"}（兼容 "device_token"）
//	POST   /panel/api/device_token                    旧版兼容：写入全局内存推送槽；配置了单文件时同步原子落盘
//	DELETE /panel/api/device_token[?all=1]            清全局；all=1 清全局 + 全部按号
//	GET    /panel/api/device_token                    脱敏状态（不含完整令牌）
//	POST   /panel/api/device_token/refresh            立即清文件缓存并淘汰过期推送
//	PUT    /panel/api/accounts/{uid}/device_token     按号推送 {"token","ttl_seconds"}（兼容 "device_token"）
//	DELETE /panel/api/accounts/{uid}/device_token     清按号推送
//
// 推送的令牌只驻留进程内存、不落盘（旧版 POST 在配置了单文件时除外）；turing-sdk / Node / Wine
// 由外部供给器运行，本仓不内置也不伪造令牌。
package panel

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/safefile"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

// deviceTokenBodySlack 推送 JSON 信封余量（字段名、ttl_seconds、转义冗余）。
const deviceTokenBodySlack = 8 << 10

// deviceTokenBodyLimit 推送请求体上限：跟随 upstream.GetDeviceTokenMaxLen() 动态取值
// （令牌上限 + 信封余量），随 device_token_max_len 配置热生效，全局/按号/旧版 POST 同一路径。
func deviceTokenBodyLimit() int64 {
	return int64(upstream.GetDeviceTokenMaxLen()) + deviceTokenBodySlack
}

// deviceTokenPutBody 推送请求体（ttl_seconds 省略/0 = 不设硬过期，上限 86400）。
type deviceTokenPutBody struct {
	Token       string `json:"token"`
	DeviceToken string `json:"device_token"`
	TTLSeconds  *int64 `json:"ttl_seconds"`
}

func (b deviceTokenPutBody) value() string {
	if b.Token != "" {
		return b.Token
	}
	return b.DeviceToken
}

func tokenPrefix(tok string) string {
	if len(tok) <= 8 {
		return tok
	}
	return tok[:8]
}

// upstreamForDeviceToken 取共享上游 client（nil 时回 501 并返回 nil）。
func (p *Panel) upstreamForDeviceToken(w http.ResponseWriter) *upstream.Client {
	if p.cfg.Upstream == nil {
		writeErr(w, http.StatusNotImplemented, "upstream client unavailable")
		return nil
	}
	return p.cfg.Upstream
}

// decodeDeviceTokenPut 解析并校验推送请求体（上限 = 令牌上限 + 信封余量；业务校验由 upstream 层做）。
func decodeDeviceTokenPut(w http.ResponseWriter, r *http.Request) (token string, ttl time.Duration, ok bool) {
	lim := deviceTokenBodyLimit()
	raw, err := io.ReadAll(io.LimitReader(r.Body, lim+1))
	if err != nil || len(raw) > int(lim) {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("invalid body (max %d KiB)", lim>>10))
		return "", 0, false
	}
	var req deviceTokenPutBody
	if err := json.Unmarshal(raw, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return "", 0, false
	}
	if req.TTLSeconds != nil {
		if *req.TTLSeconds < 0 || *req.TTLSeconds > 86400 {
			writeErr(w, http.StatusBadRequest, "ttl_seconds out of range (0..86400)")
			return "", 0, false
		}
		ttl = time.Duration(*req.TTLSeconds) * time.Second
	}
	return req.value(), ttl, true
}

// deviceTokenGet GET /panel/api/device_token —— 脱敏状态。
func (p *Panel) deviceTokenGet(w http.ResponseWriter, r *http.Request) {
	c := p.upstreamForDeviceToken(w)
	if c == nil {
		return
	}
	writeJSON(w, http.StatusOK, c.DeviceTokenStatus())
}

// deviceTokenPut PUT /panel/api/device_token —— 推送全局令牌。
func (p *Panel) deviceTokenPut(w http.ResponseWriter, r *http.Request) {
	p.deviceTokenPutForUID(w, r, "")
}

// deviceTokenPostLegacy POST /panel/api/device_token —— 旧版兼容入口：
// 同时接受 {"token":"..."} 与 {"device_token":"..."}，写入全局内存推送槽；
// 若配置了单文件 upstream.device_token_file（非目录）则同步原子落盘并失效文件缓存。
func (p *Panel) deviceTokenPostLegacy(w http.ResponseWriter, r *http.Request) {
	c := p.upstreamForDeviceToken(w)
	if c == nil {
		return
	}
	tok, ttl, ok := decodeDeviceTokenPut(w, r)
	if !ok {
		return
	}
	st, err := c.SetPushedDeviceToken("", tok, ttl)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	trimmed := strings.TrimSpace(tok)
	updatedAt := st.UpdatedAt
	if path := c.DeviceTokenFilePath(); path != "" {
		if info, statErr := os.Stat(path); statErr != nil || !info.IsDir() {
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				writeErr(w, http.StatusInternalServerError, "failed to prepare device_token directory: "+err.Error())
				return
			}
			if err := safefile.Write(path, []byte(trimmed+"\n"), 0o600); err != nil {
				writeErr(w, http.StatusInternalServerError, "failed to write device_token file: "+err.Error())
				return
			}
			c.InvalidateDeviceTokenCaches()
			if fi, fiErr := os.Stat(path); fiErr == nil {
				updatedAt = fi.ModTime().UTC().Format(time.RFC3339)
			}
			st = c.DeviceTokenStatus()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"length":          len(trimmed),
		"prefix":          tokenPrefix(trimmed),
		"updated_at":      updatedAt,
		"mode":            st.Mode,
		"source":          st.Source,
		"ready":           st.Ready,
		"stale":           st.Stale,
		"token_prefix":    st.TokenPrefix,
		"token_len":       st.TokenLen,
		"max_len":         st.MaxLen,
		"intl_enabled":    st.IntlEnabled,
		"expires_at":      st.ExpiresAt,
		"pushed_accounts": st.PushedAccounts,
	})
}

// accountDeviceTokenPut PUT /panel/api/accounts/{uid}/device_token —— 按号推送。
func (p *Panel) accountDeviceTokenPut(w http.ResponseWriter, r *http.Request) {
	p.deviceTokenPutForUID(w, r, r.PathValue("uid"))
}

func (p *Panel) deviceTokenPutForUID(w http.ResponseWriter, r *http.Request, uid string) {
	c := p.upstreamForDeviceToken(w)
	if c == nil {
		return
	}
	tok, ttl, ok := decodeDeviceTokenPut(w, r)
	if !ok {
		return
	}
	st, err := c.SetPushedDeviceToken(uid, tok, ttl)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// deviceTokenDelete DELETE /panel/api/device_token[?all=1]。
func (p *Panel) deviceTokenDelete(w http.ResponseWriter, r *http.Request) {
	c := p.upstreamForDeviceToken(w)
	if c == nil {
		return
	}
	if r.URL.Query().Get("all") == "1" {
		c.ClearAllPushedDeviceTokens()
	} else {
		c.ClearPushedDeviceToken("")
	}
	writeJSON(w, http.StatusOK, c.DeviceTokenStatus())
}

// accountDeviceTokenDelete DELETE /panel/api/accounts/{uid}/device_token。
func (p *Panel) accountDeviceTokenDelete(w http.ResponseWriter, r *http.Request) {
	c := p.upstreamForDeviceToken(w)
	if c == nil {
		return
	}
	c.ClearPushedDeviceToken(r.PathValue("uid"))
	writeJSON(w, http.StatusOK, c.DeviceTokenStatus())
}

// deviceTokenRefresh POST /panel/api/device_token/refresh —— 立即重读文件并淘汰过期条目。
func (p *Panel) deviceTokenRefresh(w http.ResponseWriter, r *http.Request) {
	c := p.upstreamForDeviceToken(w)
	if c == nil {
		return
	}
	c.InvalidateDeviceTokenCaches()
	writeJSON(w, http.StatusOK, c.DeviceTokenStatus())
}
