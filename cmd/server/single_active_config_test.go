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

func TestSingleActiveAccountConfigAndHotReload(t *testing.T) {
	c := Default()
	if c.Pool.SingleActiveAccount {
		t.Fatal("single_active_account 默认应为 false")
	}

	dir := t.TempDir()
	fp := filepath.Join(dir, "c.json")
	if err := os.WriteFile(fp, []byte(`{"pool":{"single_active_account":true}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(fp)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Pool.SingleActiveAccount {
		t.Fatal("文件 single_active_account:true 应生效")
	}

	legacy := filepath.Join(dir, "legacy.json")
	if err := os.WriteFile(legacy, []byte(`{"pool":{"max_in_flight":4}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err = Load(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if c.Pool.SingleActiveAccount {
		t.Fatal("缺键旧配置的 single_active_account 应保持 false")
	}

	t.Setenv("WB2A_SINGLE_ACTIVE_ACCOUNT", "true")
	c, err = Load("")
	if err != nil {
		t.Fatal(err)
	}
	if !c.Pool.SingleActiveAccount {
		t.Fatal("WB2A_SINGLE_ACTIVE_ACCOUNT=true 应覆盖配置")
	}
	found := false
	for _, f := range c.EnvironmentManagedFields() {
		if f == "pool.single_active_account" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("EnvironmentManagedFields 应包含 pool.single_active_account")
	}

	// config.example.json 必须包含该键且默认为 false。
	rawExample, err := os.ReadFile(filepath.Join("..", "..", "config.example.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawExample), `"single_active_account"`) {
		t.Fatal("config.example.json 缺少 pool.single_active_account")
	}
	var ex Config
	if err := json.Unmarshal(rawExample, &ex); err != nil {
		t.Fatal(err)
	}
	if ex.Pool.SingleActiveAccount {
		t.Fatal("config.example.json 的 single_active_account 应为 false")
	}

	// 热更新：保存后立即生效，不进重启清单。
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
	p.Add(&auth.Auth{UID: "u1"})
	up := upstream.New()
	sch := scheduler.New(scheduler.Config{Pool: p, Upstream: up})

	fields, err := saveConfig([]byte(`{"pool":{"single_active_account":true}}`), path, live, p, up, sch, nil, nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !p.SingleActiveAccount() {
		t.Fatal("保存 single_active_account=true 后 pool 应立即开启")
	}
	for _, f := range fields {
		if f == "pool.single_active_account" {
			t.Fatalf("single_active_account 应热生效，不应出现在重启清单: %v", fields)
		}
	}
}
