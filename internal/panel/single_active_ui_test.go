package panel

import (
	"os"
	"strings"
	"testing"
)

func TestSingleActiveAccountPanelControl(t *testing.T) {
	html, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	h := string(html)
	if !strings.Contains(h, `name="single_active_account"`) {
		t.Fatal("index.html 缺少 single_active_account 开关")
	}
	if !strings.Contains(h, "同域仅允许单账号活跃调用") {
		t.Fatal("index.html 缺少 single_active_account 文案")
	}
	js, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	want := "single_active_account: ['pool', 'single_active_account']"
	if !strings.Contains(string(js), want) {
		t.Fatalf("app.js 缺少 %q", want)
	}
}
