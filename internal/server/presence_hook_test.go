package server

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/misakano7545/workbuddy2api-panel/internal/auth"
	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
	"github.com/misakano7545/workbuddy2api-panel/internal/upstream"
)

func TestChatTriggersOnAccountActive(t *testing.T) {
	upSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"id\":\"c1\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer upSrv.Close()

	p := pool.New("")
	p.Add(&auth.Auth{
		UID:         "u-active-1",
		AccessToken: "tok-active-1",
		Domain:      "www.workbuddy.cn",
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
	})

	var mu sync.Mutex
	var touched []string
	h := NewHandler(Config{
		Pool:     p,
		Upstream: &upstream.Client{HTTP: upSrv.Client(), ChatBaseCN: upSrv.URL},
		OnAccountActive: func(uid string) {
			mu.Lock()
			touched = append(touched, uid)
			mu.Unlock()
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(`{"model":"deepseek-v4.1-flash","stream":false,"messages":[{"role":"user","content":"hi"}]}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	mu.Lock()
	defer mu.Unlock()
	if len(touched) < 2 || touched[0] != "u-active-1" || touched[len(touched)-1] != "u-active-1" {
		t.Fatalf("expected acquire and release active callbacks for u-active-1, got %v", touched)
	}
}
