package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/livecfg"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/scheduler"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

func TestDeviceTokenConfigAndHotReload(t *testing.T) {
	t.Cleanup(func() { upstream.SetDeviceTokenMaxLen(0) })

	dir := t.TempDir()
	fp := filepath.Join(dir, "c.json")
	if err := os.WriteFile(fp, []byte(`{"upstream":{"device_token_intl":true,"device_token_max_len":-10}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(fp)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Upstream.DeviceTokenIntl {
		t.Fatal("device_token_intl:true 应生效")
	}
	if c.Upstream.DeviceTokenMaxLen != 0 {
		t.Fatalf("负值 device_token_max_len 应钳 0，得到 %d", c.Upstream.DeviceTokenMaxLen)
	}

	t.Setenv("WB2A_DEVICE_TOKEN_INTL", "true")
	t.Setenv("WB2A_DEVICE_TOKEN_MAX_LEN", "131072")
	c, err = Load("")
	if err != nil {
		t.Fatal(err)
	}
	if !c.Upstream.DeviceTokenIntl || c.Upstream.DeviceTokenMaxLen != 131072 {
		t.Fatalf("env override failed: intl=%v max_len=%d", c.Upstream.DeviceTokenIntl, c.Upstream.DeviceTokenMaxLen)
	}
	managed := map[string]bool{}
	for _, f := range c.EnvironmentManagedFields() {
		managed[f] = true
	}
	for _, want := range []string{"upstream.device_token_intl", "upstream.device_token_max_len"} {
		if !managed[want] {
			t.Fatalf("EnvironmentManagedFields 缺少 %s", want)
		}
	}

	// config.example.json 必须包含新键。
	rawExample, err := os.ReadFile(filepath.Join("..", "..", "config.example.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"device_token_intl"`, `"device_token_max_len"`} {
		if !strings.Contains(string(rawExample), key) {
			t.Fatalf("config.example.json 缺少 %s", key)
		}
	}

	// 热更新：4 个 device_token* 字段均立即生效且不进重启清单。
	t.Setenv("WB2A_DEVICE_TOKEN_INTL", "")
	t.Setenv("WB2A_DEVICE_TOKEN_MAX_LEN", "")
	cfg := Default()
	if err := cfg.normalize(); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(cfg)
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	live := livecfg.New(livecfg.Snapshot{})
	p := pool.New("")
	defer p.Close()
	up := upstream.New()
	sch := scheduler.New(scheduler.Config{Pool: p, Upstream: up})

	tokFile := filepath.Join(t.TempDir(), "dt")
	if err := os.WriteFile(tokFile, []byte("v3:hot-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	body := `{"upstream":{"device_token":"v3:hot-cfg","device_token_file":` + strconvQuote(tokFile) + `,"device_token_intl":true,"device_token_max_len":32768}}`
	fields, err := saveConfig([]byte(body), path, live, p, up, sch, nil, nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fields {
		if strings.HasPrefix(f, "upstream.device_token") {
			t.Fatalf("%s 应热生效，不应出现在重启清单: %v", f, fields)
		}
	}
	if !up.DeviceTokenIntlEnabled() || upstream.GetDeviceTokenMaxLen() != 32768 || up.DeviceTokenFilePath() != tokFile {
		t.Fatalf("热生效未同步到 upstream: intl=%v max=%d file=%q", up.DeviceTokenIntlEnabled(), upstream.GetDeviceTokenMaxLen(), up.DeviceTokenFilePath())
	}
	if got := up.ResolveDeviceToken(&auth.Auth{UID: "u1", Domain: "www.codebuddy.cn"}); got != "v3:hot-file" {
		t.Fatalf("热生效后文件解析=%q want v3:hot-file", got)
	}
}

func strconvQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
