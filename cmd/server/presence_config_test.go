package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPresenceActiveWindowConfig(t *testing.T) {
	def, err := ParseConfig([]byte(`{}`))
	if err != nil {
		t.Fatalf("default config: %v", err)
	}
	if def.Upstream.PresenceActiveWindow != "5m" || def.PresenceActiveWindowDur != 5*time.Minute {
		t.Fatalf("default got %q / %v, want 5m / 5m0s", def.Upstream.PresenceActiveWindow, def.PresenceActiveWindowDur)
	}

	zero, err := ParseConfig([]byte(`{"upstream":{"presence_active_window":"0"}}`))
	if err != nil {
		t.Fatalf("zero config: %v", err)
	}
	if zero.PresenceActiveWindowDur != 0 {
		t.Fatalf("zero dur got %v, want 0", zero.PresenceActiveWindowDur)
	}

	if _, err := ParseConfig([]byte(`{"upstream":{"presence_active_window":"-1m"}}`)); err == nil {
		t.Fatal("negative duration must fail")
	}
	if _, err := ParseConfig([]byte(`{"upstream":{"presence_active_window":"bad"}}`)); err == nil {
		t.Fatal("invalid duration must fail")
	}

	t.Setenv("WB2A_PRESENCE_ACTIVE_WINDOW", "2m30s")
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{}`), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	envCfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("env override load: %v", err)
	}
	if envCfg.Upstream.PresenceActiveWindow != "2m30s" || envCfg.PresenceActiveWindowDur != 150*time.Second {
		t.Fatalf("env override got %q / %v, want 2m30s / 2m30s", envCfg.Upstream.PresenceActiveWindow, envCfg.PresenceActiveWindowDur)
	}
}
