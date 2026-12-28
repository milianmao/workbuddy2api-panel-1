package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/loginsite"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

func TestLoginDeviceTokenValidationAndMaxLen(t *testing.T) {
	t.Cleanup(func() { upstream.SetDeviceTokenMaxLen(0) })
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "")
	t.Setenv("WB2A_DEVICE_TOKEN", "")
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", "")
	t.Setenv("WB2A_DEVICE_TOKEN_FILE", "")

	tok30k := "v3:" + strings.Repeat("A", 30000)
	fp := filepath.Join(t.TempDir(), "device_token")
	if err := os.WriteFile(fp, []byte(tok30k+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", fp)
	if got := loginDeviceToken(); got != tok30k {
		t.Fatalf("30KB token file should be accepted, got len=%d", len(got))
	}

	// 超出上限或含控制字符均被拒。
	over := filepath.Join(t.TempDir(), "over")
	if err := os.WriteFile(over, []byte(strings.Repeat("B", upstream.GetDeviceTokenMaxLen()+100)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN_FILE", over)
	if got := loginDeviceToken(); got != "" {
		t.Fatalf("oversized token must be rejected, got len=%d", len(got))
	}
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "v3:bad\ntok")
	if got := loginDeviceToken(); got != "" {
		t.Fatalf("control-char token must be rejected, got %q", got)
	}
}

func TestLoginDeviceTokenIntlGate(t *testing.T) {
	t.Setenv("CODEBUDDY_LOGIN_DEVICE_TOKEN", "v3:tok")
	t.Setenv("WB2A_DEVICE_TOKEN_INTL", "")
	cn := loginsite.ForRealm(loginsite.RealmCN)
	gl := loginsite.ForRealm(loginsite.RealmGlobal)

	if got := loginDeviceTokenFor(cn); got != "v3:tok" {
		t.Fatalf("CN got %q want v3:tok", got)
	}
	if got := loginDeviceTokenFor(gl); got != "" {
		t.Fatalf("Global with WB2A_DEVICE_TOKEN_INTL unset must be empty, got %q", got)
	}
	t.Setenv("WB2A_DEVICE_TOKEN_INTL", "true")
	if got := loginDeviceTokenFor(gl); got != "v3:tok" {
		t.Fatalf("Global with WB2A_DEVICE_TOKEN_INTL=true got %q want v3:tok", got)
	}
}
