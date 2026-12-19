package automation

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/files"
	"personal-server/internal/httputil"
)

type AuditFunc func(r *http.Request, category, action, target, detail string)
type NotifyFunc func(dedupeKey, level, category, title, message string)

type ScheduledTask struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"` // "recycle_cleanup" | "backup" | "shell"
	Schedule   string `json:"schedule"`
	ConfigJSON string `json:"configJson"`
	Enabled    bool   `json:"enabled"`
	LastRunAt  int64  `json:"lastRunAt"`
	LastStatus string `json:"lastStatus"`
	LastOutput string `json:"lastOutput"`
	CreatedAt  int64  `json:"createdAt"`
}

type Service struct {
	db       *sql.DB
	jail     *files.Jail
	auditFn  AuditFunc
	notifyFn NotifyFunc
	bgOnce   sync.Once
}

func NewService(conn *sql.DB, jail *files.Jail) *Service {
	return &Service{
		db:   conn,
		jail: jail,
	}
}

func (s *Service) SetAuditLogger(fn AuditFunc) {
	s.auditFn = fn
}

func (s *Service) SetNotifier(fn NotifyFunc) {
	s.notifyFn = fn
}

func (s *Service) StartBackground(ctx context.Context) {
	s.bgOnce.Do(func() {
		go func() {
			// Align roughly to minute ticks
			ticker := time.NewTicker(1 * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case now := <-ticker.C:
					s.tickDueTasks(ctx, now)
				}
			}
		}()
	})
}

func (s *Service) tickDueTasks(ctx context.Context, now time.Time) {
	tasks, err := s.ListTasks()
	if err != nil {
		return
	}
	for _, task := range tasks {
		if !task.Enabled {
			continue
		}
		if !CronMatches(task.Schedule, now) {
			continue
		}
		// Prevent duplicate run within the same minute
		if task.LastRunAt > 0 && now.Unix()-task.LastRunAt < 55 {
			continue
		}
		tID := task.ID
		go func() {
			runCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
			defer cancel()
			_, _ = s.RunTask(runCtx, tID)
		}()
	}
}

func (s *Service) ListTasks() ([]ScheduledTask, error) {
	rows, err := s.db.Query(
		`SELECT id, name, kind, schedule, config_json, enabled, last_run_at, last_status, last_output, created_at
		 FROM scheduled_tasks ORDER BY id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]ScheduledTask, 0)
	for rows.Next() {
		var t ScheduledTask
		var enabledInt int
		if err := rows.Scan(&t.ID, &t.Name, &t.Kind, &t.Schedule, &t.ConfigJSON, &enabledInt, &t.LastRunAt, &t.LastStatus, &t.LastOutput, &t.CreatedAt); err != nil {
			continue
		}
		t.Enabled = enabledInt == 1
		out = append(out, t)
	}
	return out, nil
}

func (s *Service) getTask(id int64) (ScheduledTask, error) {
	var t ScheduledTask
	var enabledInt int
	err := s.db.QueryRow(
		`SELECT id, name, kind, schedule, config_json, enabled, last_run_at, last_status, last_output, created_at
		 FROM scheduled_tasks WHERE id = ?`,
		id,
	).Scan(&t.ID, &t.Name, &t.Kind, &t.Schedule, &t.ConfigJSON, &enabledInt, &t.LastRunAt, &t.LastStatus, &t.LastOutput, &t.CreatedAt)
	t.Enabled = enabledInt == 1
	return t, err
}

func (s *Service) RunTask(ctx context.Context, id int64) (string, error) {
	task, err := s.getTask(id)
	if err != nil {
		return "", errors.New("예약 작업을 찾을 수 없습니다")
	}

	var output string
	var runErr error

	switch task.Kind {
	case "recycle_cleanup":
		var cfg struct {
			RootID  string `json:"rootId"`
			MaxDays int    `json:"maxDays"`
		}
		_ = json.Unmarshal([]byte(task.ConfigJSON), &cfg)
		if cfg.MaxDays <= 0 {
			cfg.MaxDays = 30
		}
		output, runErr = s.runRecycleCleanup(cfg.RootID, cfg.MaxDays)
	case "backup":
		var cfg struct {
			BackupID int64 `json:"backupId"`
		}
		_ = json.Unmarshal([]byte(task.ConfigJSON), &cfg)
		if cfg.BackupID <= 0 {
			runErr = errors.New("연결된 백업 작업 ID가 없습니다")
		} else {
			output, runErr = s.RunBackup(ctx, cfg.BackupID)
		}
	case "shell":
		var cfg struct {
			Command string `json:"command"`
		}
		_ = json.Unmarshal([]byte(task.ConfigJSON), &cfg)
		output, runErr = runShellCommand(ctx, cfg.Command)
	default:
		runErr = fmt.Errorf("지원하지 않는 작업 유형입니다: %s", task.Kind)
	}

	status := "ok"
	if runErr != nil {
		status = "error"
		if output == "" {
			output = runErr.Error()
		} else {
			output = output + "\n" + runErr.Error()
		}
		if s.notifyFn != nil {
			s.notifyFn(
				fmt.Sprintf("task_err_%d_%d", task.ID, time.Now().Unix()/3600),
				"error",
				"scheduler",
				fmt.Sprintf("예약 작업 실패: %s", task.Name),
				truncateOutput(output, 240),
			)
		}
	}

	trimmedOut := truncateOutput(output, 4000)
	_, _ = s.db.Exec(
		`UPDATE scheduled_tasks SET last_run_at = ?, last_status = ?, last_output = ? WHERE id = ?`,
		time.Now().Unix(), status, trimmedOut, task.ID,
	)
	return trimmedOut, runErr
}

func truncateOutput(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "...(생략)"
}

func (s *Service) runRecycleCleanup(rootID string, maxDays int) (string, error) {
	cutoff := time.Now().Add(-time.Duration(maxDays) * 24 * time.Hour)
	roots := s.jail.Roots()
	removed := 0
	for _, r := range roots {
		if rootID != "" && r.ID != rootID {
			continue
		}
		if r.ReadOnly {
			continue
		}
		recycleDir := filepath.Join(r.Path, "#recycle")
		entries, err := os.ReadDir(recycleDir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if ent.Name() == ".meta" {
				continue
			}
			info, infoErr := ent.Info()
			if infoErr != nil {
				continue
			}
			if info.ModTime().Before(cutoff) {
				full := filepath.Join(recycleDir, ent.Name())
				if os.RemoveAll(full) == nil {
					_ = os.Remove(filepath.Join(recycleDir, ".meta", ent.Name()+".json"))
					removed++
				}
			}
		}
	}
	return fmt.Sprintf("%d일 이상 경과한 휴지통 항목 %d개 정리 완료", maxDays, removed), nil
}

func runShellCommand(ctx context.Context, command string) (string, error) {
	cmdText := strings.TrimSpace(command)
	if cmdText == "" {
		return "", errors.New("실행할 셸 명령어가 비어 있습니다")
	}
	cmdCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, "/bin/sh", "-c", cmdText)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}

func (s *Service) Routes(accessTier string) chi.Router {
	r := chi.NewRouter()

	// Scheduled Tasks
	r.Get("/tasks", s.handleListTasks)
	r.Post("/tasks", s.handleCreateTask(accessTier))
	r.Patch("/tasks/{id}", s.handleUpdateTask)
	r.Delete("/tasks/{id}", s.handleDeleteTask)
	r.Post("/tasks/{id}/run", s.handleRunTask(accessTier))

	// Backup Jobs
	r.Get("/backups", s.handleListBackups)
	r.Post("/backups", s.handleCreateBackup)
	r.Delete("/backups/{id}", s.handleDeleteBackup)
	r.Post("/backups/{id}/run", s.handleRunBackup)
	r.Get("/backups/{id}/snapshots", s.handleListSnapshots)
	r.Post("/backups/{id}/restore", s.handleRestoreSnapshot)

	return r
}

func (s *Service) handleListTasks(w http.ResponseWriter, _ *http.Request) {
	tasks, err := s.ListTasks()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "작업 목록을 불러오지 못했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

func (s *Service) handleCreateTask(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name       string          `json:"name"`
			Kind       string          `json:"kind"`
			Schedule   string          `json:"schedule"`
			ConfigJSON json.RawMessage `json:"config"`
			Enabled    *bool           `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			httputil.WriteError(w, http.StatusBadRequest, "작업 이름을 입력하세요.")
			return
		}
		if req.Kind != "recycle_cleanup" && req.Kind != "backup" && req.Kind != "shell" {
			httputil.WriteError(w, http.StatusBadRequest, "지원하지 않는 작업 유형입니다.")
			return
		}
		if req.Kind == "shell" && accessTier != "private" {
			httputil.WriteError(w, http.StatusForbidden, "셸 스크립트 작업은 내부 관리망(Tailscale)에서만 생성할 수 있습니다.")
			return
		}
		normSched, err := NormalizeSchedule(req.Schedule)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		cfgStr := "{}"
		if len(req.ConfigJSON) > 0 {
			cfgStr = string(req.ConfigJSON)
		}
		enabled := 1
		if req.Enabled != nil && !*req.Enabled {
			enabled = 0
		}
		now := time.Now().Unix()
		res, err := s.db.Exec(
			`INSERT INTO scheduled_tasks (name, kind, schedule, config_json, enabled, created_at)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			name, req.Kind, normSched, cfgStr, enabled, now,
		)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "예약 작업 저장에 실패했습니다.")
			return
		}
		id, _ := res.LastInsertId()
		task, _ := s.getTask(id)
		if s.auditFn != nil {
			s.auditFn(r, "system", "예약 작업 생성", name, normSched)
		}
		httputil.WriteJSON(w, http.StatusCreated, map[string]any{"task": task})
	}
}

func (s *Service) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 작업 ID입니다.")
		return
	}
	var req struct {
		Enabled  *bool   `json:"enabled"`
		Schedule *string `json:"schedule"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
		return
	}
	if req.Enabled != nil {
		v := 0
		if *req.Enabled {
			v = 1
		}
		_, _ = s.db.Exec(`UPDATE scheduled_tasks SET enabled = ? WHERE id = ?`, v, id)
	}
	if req.Schedule != nil {
		norm, err := NormalizeSchedule(*req.Schedule)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		_, _ = s.db.Exec(`UPDATE scheduled_tasks SET schedule = ? WHERE id = ?`, norm, id)
	}
	task, err := s.getTask(id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "작업을 찾을 수 없습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"task": task})
}

func (s *Service) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 작업 ID입니다.")
		return
	}
	_, _ = s.db.Exec(`DELETE FROM scheduled_tasks WHERE id = ?`, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handleRunTask(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 작업 ID입니다.")
			return
		}
		task, err := s.getTask(id)
		if err != nil {
			httputil.WriteError(w, http.StatusNotFound, "작업을 찾을 수 없습니다.")
			return
		}
		if task.Kind == "shell" && accessTier != "private" {
			httputil.WriteError(w, http.StatusForbidden, "셸 스크립트 실행은 내부 관리망(Tailscale)에서만 가능합니다.")
			return
		}
		out, runErr := s.RunTask(r.Context(), id)
		updated, _ := s.getTask(id)
		if runErr != nil {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{
				"ok":     false,
				"output": out,
				"error":  runErr.Error(),
				"task":   updated,
			})
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"output": out,
			"task":   updated,
		})
	}
}

func (s *Service) handleListBackups(w http.ResponseWriter, _ *http.Request) {
	jobs, err := s.ListBackups()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "백업 작업 목록을 불러오지 못했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"backups": jobs})
}

func (s *Service) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string `json:"name"`
		SrcRootID  string `json:"srcRootId"`
		SrcRelPath string `json:"srcRelPath"`
		DstRootID  string `json:"dstRootId"`
		DstRelPath string `json:"dstRelPath"`
		Mode       string `json:"mode"`
		KeepCount  int    `json:"keepCount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || req.SrcRootID == "" || req.DstRootID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "백업 이름, 원본 및 대상 공유 폴더를 선택하세요.")
		return
	}
	if req.Mode != "archive" && req.Mode != "mirror" {
		req.Mode = "archive"
	}
	if req.KeepCount <= 0 {
		req.KeepCount = 5
	}
	if req.KeepCount > 50 {
		req.KeepCount = 50
	}
	if _, _, err := s.jail.ResolveExisting(req.SrcRootID, req.SrcRelPath); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "원본 폴더를 찾을 수 없습니다.")
		return
	}
	if err := s.jail.CheckWritable(req.DstRootID, "private"); err != nil {
		httputil.WriteError(w, http.StatusForbidden, "대상 공유 폴더가 읽기 전용입니다.")
		return
	}
	now := time.Now().Unix()
	res, err := s.db.Exec(
		`INSERT INTO backup_jobs (name, src_root_id, src_rel_path, dst_root_id, dst_rel_path, mode, keep_count, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		name, req.SrcRootID, strings.Trim(req.SrcRelPath, "/"), req.DstRootID, strings.Trim(req.DstRelPath, "/"), req.Mode, req.KeepCount, now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "백업 작업 생성에 실패했습니다.")
		return
	}
	id, _ := res.LastInsertId()
	job, _ := s.getBackup(id)
	if s.auditFn != nil {
		s.auditFn(r, "system", "백업 작업 생성", name, req.SrcRootID+" -> "+req.DstRootID)
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{"backup": job})
}

func (s *Service) handleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 백업 ID입니다.")
		return
	}
	_, _ = s.db.Exec(`DELETE FROM backup_jobs WHERE id = ?`, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handleRunBackup(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 백업 ID입니다.")
		return
	}
	summary, runErr := s.RunBackup(r.Context(), id)
	job, _ := s.getBackup(id)
	if runErr != nil {
		httputil.WriteError(w, http.StatusInternalServerError, runErr.Error())
		return
	}
	if s.auditFn != nil {
		s.auditFn(r, "system", "백업 실행", job.Name, summary)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"summary": summary,
		"backup":  job,
	})
}

func (s *Service) handleListSnapshots(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 백업 ID입니다.")
		return
	}
	snaps, err := s.ListSnapshots(id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"snapshots": snaps})
}

func (s *Service) handleRestoreSnapshot(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 백업 ID입니다.")
		return
	}
	var req struct {
		ArchiveName string `json:"archiveName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
		return
	}
	restored, err := s.RestoreSnapshot(id, req.ArchiveName)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "복원에 실패했습니다: "+err.Error())
		return
	}
	if s.auditFn != nil {
		s.auditFn(r, "system", "백업 복원", req.ArchiveName, fmt.Sprintf("%d개 파일 복원", restored))
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"restoredCount": restored,
	})
}
