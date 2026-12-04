package logs

import (
	"context"
	"database/sql"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/auth"
	"personal-server/internal/httputil"
)

type AuditLogEntry struct {
	ID        int64  `json:"id"`
	Level     string `json:"level"`
	Category  string `json:"category"`
	Actor     string `json:"actor"`
	Action    string `json:"action"`
	Target    string `json:"target"`
	Detail    string `json:"detail"`
	CreatedAt int64  `json:"createdAt"`
}

type Service struct {
	db *sql.DB
}

func NewService(conn *sql.DB) *Service {
	s := &Service{db: conn}
	s.Record("info", "system", "system", "서버 시작", "personal-server", "서비스가 시작되었습니다.")
	return s
}

func (s *Service) Record(level, category, actor, action, target, detail string) {
	if level == "" {
		level = "info"
	}
	if category == "" {
		category = "system"
	}
	_, _ = s.db.Exec(
		`INSERT INTO audit_logs (level, category, actor, action, target, detail, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		level, category, actor, action, target, detail, time.Now().Unix(),
	)
	_, _ = s.db.Exec(
		`DELETE FROM audit_logs
		 WHERE id NOT IN (SELECT id FROM audit_logs ORDER BY created_at DESC, id DESC LIMIT 500)`,
	)
}

func (s *Service) RecordFromRequest(r *http.Request, category, action, target, detail string) {
	actor := "admin"
	if r != nil {
		if u, ok := auth.UserFromContext(r.Context()); ok && u.Username != "" {
			actor = u.Username
		}
	}
	s.Record("info", category, actor, action, target, detail)
}

func (s *Service) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/audit", s.handleAuditLogs)
	r.Delete("/audit", s.handleClearAuditLogs)
	r.Get("/system", s.handleSystemLogs)
	return r
}

func (s *Service) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	category := strings.TrimSpace(q.Get("category"))
	keyword := strings.ToLower(strings.TrimSpace(q.Get("q")))
	limit := 120
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 300 {
			limit = n
		}
	}

	var rows *sql.Rows
	var err error
	if category != "" && category != "all" {
		rows, err = s.db.Query(
			`SELECT id, level, category, actor, action, target, detail, created_at
			 FROM audit_logs
			 WHERE category = ?
			 ORDER BY created_at DESC, id DESC
			 LIMIT ?`,
			category, limit,
		)
	} else {
		rows, err = s.db.Query(
			`SELECT id, level, category, actor, action, target, detail, created_at
			 FROM audit_logs
			 ORDER BY created_at DESC, id DESC
			 LIMIT ?`,
			limit,
		)
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "감사 로그를 불러오지 못했습니다.")
		return
	}
	defer func() { _ = rows.Close() }()

	items := make([]AuditLogEntry, 0)
	for rows.Next() {
		var it AuditLogEntry
		if scanErr := rows.Scan(&it.ID, &it.Level, &it.Category, &it.Actor, &it.Action, &it.Target, &it.Detail, &it.CreatedAt); scanErr != nil {
			continue
		}
		if keyword != "" {
			haystack := strings.ToLower(it.Action + " " + it.Target + " " + it.Detail + " " + it.Actor)
			if !strings.Contains(haystack, keyword) {
				continue
			}
		}
		items = append(items, it)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"logs": items,
	})
}

func (s *Service) handleClearAuditLogs(w http.ResponseWriter, _ *http.Request) {
	if _, err := s.db.Exec(`DELETE FROM audit_logs`); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "로그 삭제에 실패했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handleSystemLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lines := 150
	if raw := strings.TrimSpace(q.Get("lines")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 20 && n <= 500 {
			lines = n
		}
	}
	keyword := strings.ToLower(strings.TrimSpace(q.Get("q")))

	if runtime.GOOS != "linux" {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"available": false,
			"source":    "systemd (journalctl)",
			"message":   "시스템 서비스 로그는 Ubuntu Linux(systemd) 환경에서 journalctl을 통해 제공됩니다.",
			"lines":     []string{},
		})
		return
	}

	jPath, err := exec.LookPath("journalctl")
	if err != nil {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"available": false,
			"source":    "systemd (journalctl)",
			"message":   "journalctl 명령을 찾을 수 없습니다.",
			"lines":     []string{},
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	out, runErr := exec.CommandContext(ctx, jPath, "-u", "personal-server", "-n", strconv.Itoa(lines), "--no-pager", "-o", "short-iso").Output()
	if runErr != nil && len(out) == 0 {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"available": false,
			"source":    "journalctl -u personal-server",
			"message":   "journalctl 로그를 읽을 권한이 없거나 personal-server 서비스 로그가 없습니다.",
			"lines":     []string{},
		})
		return
	}

	rawLines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	filtered := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(trimmed), keyword) {
			continue
		}
		filtered = append(filtered, trimmed)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"available": true,
		"source":    "journalctl -u personal-server",
		"message":   "",
		"lines":     filtered,
	})
}
