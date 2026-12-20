package notifications

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/httputil"
	"personal-server/internal/monitor"
)

type Notification struct {
	ID        int64  `json:"id"`
	Level     string `json:"level"`    // "info" | "warning" | "critical"
	Category  string `json:"category"` // "system" | "security" | "storage"
	Title     string `json:"title"`
	Message   string `json:"message"`
	Read      bool   `json:"read"`
	CreatedAt int64  `json:"createdAt"`
}

type Service struct {
	db              *sql.DB
	monitor         *monitor.Service
	mu              sync.Mutex
	lastChk         time.Time
	bgOnce          sync.Once
	telegramAPIBase string
	httpClient      *http.Client
}

func NewService(conn *sql.DB, monitorSvc *monitor.Service) *Service {
	s := &Service{
		db:      conn,
		monitor: monitorSvc,
	}
	s.Add(
		fmt.Sprintf("boot:%s", time.Now().Format("2006-01-02T15:04")),
		"info",
		"system",
		"서버가 시작되었습니다",
		"시스템 서비스가 정상적으로 온라인 상태가 되었습니다.",
	)
	return s
}

func (s *Service) StartBackground(ctx context.Context) {
	s.bgOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(1 * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					s.syncSystemEvents()
				}
			}
		}()
	})
}

func (s *Service) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", s.handleList)
	r.Post("/read-all", s.handleReadAll)
	r.Post("/{id}/read", s.handleMarkRead)
	r.Delete("/{id}", s.handleDelete)
	r.Delete("/", s.handleClearAll)
	r.Get("/webhooks", s.handleGetWebhooks)
	r.Put("/webhooks", s.handleSaveWebhooks)
	r.Post("/webhooks/test", s.handleTestWebhooks)
	return r
}

func (s *Service) Add(dedupeKey, level, category, title, message string) {
	if level == "error" {
		level = "critical"
	} else if level != "warning" && level != "critical" {
		level = "info"
	}
	if category != "security" && category != "storage" && category != "scheduler" {
		category = "system"
	}
	now := time.Now().Unix()
	var inserted bool
	if strings.TrimSpace(dedupeKey) != "" {
		res, err := s.db.Exec(
			`INSERT OR IGNORE INTO notifications (dedupe_key, level, category, title, message, read, created_at)
			 VALUES (?, ?, ?, ?, ?, 0, ?)`,
			dedupeKey, level, category, title, message, now,
		)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				inserted = true
			}
		}
	} else {
		res, err := s.db.Exec(
			`INSERT INTO notifications (dedupe_key, level, category, title, message, read, created_at)
			 VALUES ('', ?, ?, ?, ?, 0, ?)`,
			level, category, title, message, now,
		)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				inserted = true
			}
		}
	}
	_, _ = s.db.Exec(
		`DELETE FROM notifications
		 WHERE id NOT IN (SELECT id FROM notifications ORDER BY created_at DESC, id DESC LIMIT 300)`,
	)
	if inserted {
		s.dispatchPushAsync(level, category, title, message)
	}
}

func (s *Service) syncSystemEvents() {
	s.mu.Lock()
	if time.Since(s.lastChk) < 10*time.Second {
		s.mu.Unlock()
		return
	}
	s.lastChk = time.Now()
	s.mu.Unlock()

	// 1. Sync recent failed login attempts from login_history
	rows, err := s.db.Query(
		`SELECT id, username, ip_address, reason, created_at
		 FROM login_history
		 WHERE success = 0
		 ORDER BY id DESC
		 LIMIT 10`,
	)
	if err == nil {
		type failRow struct {
			id        int64
			username  string
			ip        string
			reason    string
			createdAt int64
		}
		var fails []failRow
		for rows.Next() {
			var f failRow
			if scanErr := rows.Scan(&f.id, &f.username, &f.ip, &f.reason, &f.createdAt); scanErr == nil {
				fails = append(fails, f)
			}
		}
		_ = rows.Close()

		for _, f := range fails {
			userLabel := strings.TrimSpace(f.username)
			if userLabel == "" {
				userLabel = "알 수 없는 계정"
			}
			level := "warning"
			if strings.Contains(f.reason, "제한") {
				level = "critical"
			}
			msg := fmt.Sprintf("%s (%s) · %s", userLabel, f.ip, f.reason)
			res, execErr := s.db.Exec(
				`INSERT OR IGNORE INTO notifications (dedupe_key, level, category, title, message, read, created_at)
				 VALUES (?, ?, 'security', '로그인 실패 감지', ?, 0, ?)`,
				fmt.Sprintf("login-fail:%d", f.id),
				level,
				msg,
				f.createdAt,
			)
			if execErr == nil {
				if n, _ := res.RowsAffected(); n > 0 && time.Now().Unix()-f.createdAt <= 600 {
					s.dispatchPushAsync(level, "security", "로그인 실패 감지", msg)
				}
			}
		}
	}

	// 2. Check storage disk capacity thresholds (80% warning, 90% critical)
	var disks []monitor.DiskStat
	if s.monitor != nil {
		disks = s.monitor.Snapshot("private").Disks
	} else {
		disks = monitor.CollectStorageDisks()
	}
	dayKey := time.Now().Format("2006-01-02")
	for _, d := range disks {
		if d.UsedPercent >= 90 {
			s.Add(
				fmt.Sprintf("disk-crit:%s:%s", d.ID, dayKey),
				"critical",
				"storage",
				fmt.Sprintf("스토리지 용량 부족 (%s)", d.Name),
				fmt.Sprintf("사용률이 %.1f%%에 도달했습니다. 불필요한 파일을 정리하세요.", d.UsedPercent),
			)
		} else if d.UsedPercent >= 80 {
			s.Add(
				fmt.Sprintf("disk-warn:%s:%s", d.ID, dayKey),
				"warning",
				"storage",
				fmt.Sprintf("스토리지 사용량 주의 (%s)", d.Name),
				fmt.Sprintf("사용률이 %.1f%%입니다.", d.UsedPercent),
			)
		}
	}
}

func (s *Service) handleList(w http.ResponseWriter, _ *http.Request) {
	s.syncSystemEvents()

	rows, err := s.db.Query(
		`SELECT id, level, category, title, message, read, created_at
		 FROM notifications
		 WHERE dismissed = 0
		 ORDER BY created_at DESC, id DESC
		 LIMIT 50`,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "알림 목록을 불러오지 못했습니다.")
		return
	}
	defer func() { _ = rows.Close() }()

	items := make([]Notification, 0)
	unread := 0
	for rows.Next() {
		var n Notification
		var readInt int
		if err := rows.Scan(&n.ID, &n.Level, &n.Category, &n.Title, &n.Message, &readInt, &n.CreatedAt); err != nil {
			continue
		}
		n.Read = readInt == 1
		if !n.Read {
			unread++
		}
		items = append(items, n)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"notifications": items,
		"unreadCount":   unread,
	})
}

func (s *Service) handleReadAll(w http.ResponseWriter, _ *http.Request) {
	if _, err := s.db.Exec(`UPDATE notifications SET read = 1 WHERE read = 0 AND dismissed = 0`); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "알림 읽음 처리에 실패했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handleMarkRead(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 알림 ID가 아닙니다.")
		return
	}
	_, _ = s.db.Exec(`UPDATE notifications SET read = 1 WHERE id = ?`, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 알림 ID가 아닙니다.")
		return
	}
	_, _ = s.db.Exec(`UPDATE notifications SET dismissed = 1, read = 1 WHERE id = ?`, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handleClearAll(w http.ResponseWriter, _ *http.Request) {
	if _, err := s.db.Exec(`UPDATE notifications SET dismissed = 1, read = 1 WHERE dismissed = 0`); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "알림 비우기에 실패했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
