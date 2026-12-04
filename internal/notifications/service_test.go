package notifications

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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
