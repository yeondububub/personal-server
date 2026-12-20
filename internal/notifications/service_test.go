package notifications

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"personal-server/internal/db"
)

func TestNotificationLifecycleAndDedupe(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "notif.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer func() { _ = conn.Close() }()

	_, err = conn.Exec(
		`INSERT INTO login_history (username, ip_address, user_agent, access_tier, success, reason, created_at)
		 VALUES ('admin', '1.2.3.4', 'Chrome', 'public', 0, '비밀번호 불일치', ?)`,
		time.Now().Unix(),
	)
	if err != nil {
		t.Fatalf("insert login_history: %v", err)
	}

	svc := NewService(conn, nil)
	svc.Add("dup-key", "warning", "storage", "경고 1", "메시지")
	svc.Add("dup-key", "warning", "storage", "경고 1 중복", "무시되어야 함")

	r := svc.Routes()

	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listRec.Code)
	}
	var resp struct {
		Notifications []Notification `json:"notifications"`
		UnreadCount   int            `json:"unreadCount"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	// At least boot + dup-key (1) + login-fail (1)
	if len(resp.Notifications) < 3 || resp.UnreadCount < 3 {
		t.Fatalf("expected >= 3 unread notifications, got len=%d unread=%d", len(resp.Notifications), resp.UnreadCount)
	}

	readAllRec := httptest.NewRecorder()
	r.ServeHTTP(readAllRec, httptest.NewRequest(http.MethodPost, "/read-all", nil))
	if readAllRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on read-all, got %d", readAllRec.Code)
	}

	clearRec := httptest.NewRecorder()
	r.ServeHTTP(clearRec, httptest.NewRequest(http.MethodDelete, "/", nil))
	if clearRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on clear, got %d", clearRec.Code)
	}

	// Force re-sync after clear: dismissed notifications must NOT resurrect as unread.
	svc.lastChk = time.Time{}
	afterClearRec := httptest.NewRecorder()
	r.ServeHTTP(afterClearRec, httptest.NewRequest(http.MethodGet, "/", nil))
	var afterResp struct {
		Notifications []Notification `json:"notifications"`
		UnreadCount   int            `json:"unreadCount"`
	}
	if err := json.Unmarshal(afterClearRec.Body.Bytes(), &afterResp); err != nil {
		t.Fatalf("unmarshal after clear: %v", err)
	}
	if len(afterResp.Notifications) != 0 || afterResp.UnreadCount != 0 {
		t.Fatalf("expected 0 notifications after clear+resync, got len=%d unread=%d", len(afterResp.Notifications), afterResp.UnreadCount)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}

func TestWebhookDiscordTelegramDeliveryAndLevelFilter(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "webhook.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer func() { _ = conn.Close() }()

	var discordHits atomic.Int32
	var telegramHits atomic.Int32

	mockClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			if r.URL.Path == "/discord" {
				discordHits.Add(1)
				rec.WriteHeader(http.StatusNoContent)
			} else {
				telegramHits.Add(1)
				rec.WriteHeader(http.StatusOK)
				_, _ = rec.Write([]byte(`{"ok":true}`))
			}
			return rec.Result(), nil
		}),
	}

	svc := NewService(conn, nil)
	svc.telegramAPIBase = "https://telegram.mock"
	svc.httpClient = mockClient
	r := svc.Routes()

	cfg := WebhookConfig{
		Enabled:           true,
		MinLevel:          "warning",
		DiscordEnabled:    true,
		DiscordWebhookURL: "https://discord.mock/discord",
		TelegramEnabled:   true,
		TelegramBotToken:  "12345:ABCDE",
		TelegramChatID:    "-100987654",
	}
	rawCfg, _ := json.Marshal(cfg)
	putRec := httptest.NewRecorder()
	r.ServeHTTP(putRec, httptest.NewRequest(http.MethodPut, "/webhooks", bytes.NewReader(rawCfg)))
	if putRec.Code != http.StatusOK {
		t.Fatalf("save webhooks failed: %d %s", putRec.Code, putRec.Body.String())
	}

	// 1. Synchronous test endpoint should hit both Discord and Telegram
	testRec := httptest.NewRecorder()
	r.ServeHTTP(testRec, httptest.NewRequest(http.MethodPost, "/webhooks/test", nil))
	if testRec.Code != http.StatusOK {
		t.Fatalf("test webhook failed: %d %s", testRec.Code, testRec.Body.String())
	}
	if discordHits.Load() != 1 || telegramHits.Load() != 1 {
		t.Fatalf("expected 1 hit each after test, got discord=%d telegram=%d", discordHits.Load(), telegramHits.Load())
	}

	// 2. "info" level should be filtered out when MinLevel == "warning"
	svc.Add("info-1", "info", "system", "일반 안내", "발송되면 안 됨")
	time.Sleep(80 * time.Millisecond)
	if discordHits.Load() != 1 || telegramHits.Load() != 1 {
		t.Fatalf("info event should not trigger push when minLevel=warning")
	}

	// 3. "critical" level should dispatch once, and duplicate dedupeKey must NOT dispatch again
	svc.Add("crit-1", "critical", "storage", "디스크 위험", "95% 도달")
	svc.Add("crit-1", "critical", "storage", "디스크 위험", "95% 도달")
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (discordHits.Load() < 2 || telegramHits.Load() < 2) {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(60 * time.Millisecond)
	if discordHits.Load() != 2 || telegramHits.Load() != 2 {
		t.Fatalf("expected exactly 2 hits each after deduped critical alert, got discord=%d telegram=%d", discordHits.Load(), telegramHits.Load())
	}
}
