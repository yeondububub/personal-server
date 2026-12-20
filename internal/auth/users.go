package auth

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/httputil"
)

var validUsernameRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{2,32}$`)

type ManagedUser struct {
	ID          int64             `json:"id"`
	Username    string            `json:"username"`
	Role        string            `json:"role"`
	TOTPEnabled bool              `json:"totpEnabled"`
	CreatedAt   int64             `json:"createdAt"`
	Permissions map[string]string `json:"permissions"`
}

func normalizeRole(role string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin":
		return "admin", true
	case "user":
		return "user", true
	default:
		return "", false
	}
}

func normalizeMountPerm(perm string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(perm)) {
	case "rw", "ro", "none":
		return strings.ToLower(strings.TrimSpace(perm)), true
	default:
		return "", false
	}
}

// CheckMountPermission evaluates whether a user can read and/or write to a mount root.
// Admins always have full read/write access (subject to the mount's own ReadOnly flag).
// Non-admin users default to "none" unless explicitly granted "ro" or "rw".
func (s *Service) CheckMountPermission(userID int64, role, rootID string) (canRead bool, canWrite bool) {
	if role == "admin" {
		return true, true
	}
	now := time.Now()
	s.cacheMu.RLock()
	cached, ok := s.permCache[userID]
	var perm string
	if ok && now.Before(cached.cachedUntil) {
		perm = cached.perms[rootID]
		s.cacheMu.RUnlock()
	} else {
		s.cacheMu.RUnlock()
		loaded := s.userPermissionsMap(userID)
		perm = loaded[rootID]
		s.cacheMu.Lock()
		if len(s.permCache) > 256 {
			clear(s.permCache)
		}
		s.permCache[userID] = cachedPermsEntry{
			perms:       loaded,
			cachedUntil: now.Add(authCacheTTL),
		}
		s.cacheMu.Unlock()
	}
	switch perm {
	case "rw":
		return true, true
	case "ro":
		return true, false
	default:
		return false, false
	}
}

func (s *Service) userPermissionsMap(userID int64) map[string]string {
	out := make(map[string]string)
	rows, err := s.db.Query(
		`SELECT root_id, permission FROM user_mount_permissions WHERE user_id = ?`,
		userID,
	)
	if err != nil {
		return out
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var rootID, perm string
		if err := rows.Scan(&rootID, &perm); err == nil {
			out[rootID] = perm
		}
	}
	return out
}

func (s *Service) countAdmins() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&n)
	return n, err
}

func (s *Service) AdminUserRoutes() chi.Router {
	r := chi.NewRouter()
	r.Use(s.RequireAdmin)
	r.Get("/", s.handleListUsers)
	r.Post("/", s.handleCreateUser)
	r.Patch("/{id}", s.handleUpdateUser)
	r.Put("/{id}/permissions", s.handleSetUserPermissions)
	r.Delete("/{id}", s.handleDeleteUser)
	return r
}

func (s *Service) handleListUsers(w http.ResponseWriter, _ *http.Request) {
	rows, err := s.db.Query(
		`SELECT id, username, role, totp_enabled, created_at
		 FROM users
		 ORDER BY CASE WHEN role = 'admin' THEN 0 ELSE 1 END, id ASC`,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "사용자 목록을 불러오지 못했습니다.")
		return
	}
	defer func() { _ = rows.Close() }()

	users := make([]ManagedUser, 0)
	for rows.Next() {
		var u ManagedUser
		var totpInt int
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &totpInt, &u.CreatedAt); err != nil {
			continue
		}
		if u.Role == "" {
			u.Role = "admin"
		}
		u.TOTPEnabled = totpInt == 1
		users = append(users, u)
	}
	_ = rows.Close()

	for i := range users {
		users[i].Permissions = s.userPermissionsMap(users[i].ID)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"users": users})
}

type createUserRequest struct {
	Username    string            `json:"username"`
	Password    string            `json:"password"`
	Role        string            `json:"role"`
	Permissions map[string]string `json:"permissions"`
}

func (s *Service) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}
	username := strings.TrimSpace(req.Username)
	if !validUsernameRe.MatchString(username) {
		httputil.WriteError(w, http.StatusBadRequest, "아이디는 2~32자의 영문, 숫자, ., _, -만 사용할 수 있습니다.")
		return
	}
	if len(req.Password) < 8 {
		httputil.WriteError(w, http.StatusBadRequest, "비밀번호는 8자 이상이어야 합니다.")
		return
	}
	role := "user"
	if strings.TrimSpace(req.Role) != "" {
		rNorm, ok := normalizeRole(req.Role)
		if !ok {
			httputil.WriteError(w, http.StatusBadRequest, "역할은 admin 또는 user여야 합니다.")
			return
		}
		role = rNorm
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "비밀번호 해시 생성에 실패했습니다.")
		return
	}

	now := time.Now().Unix()
	res, err := s.db.Exec(
		`INSERT INTO users (username, password_hash, role, created_at) VALUES (?, ?, ?, ?)`,
		username,
		hash,
		role,
		now,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			httputil.WriteError(w, http.StatusConflict, "이미 존재하는 사용자 아이디입니다.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "사용자 생성에 실패했습니다.")
		return
	}

	userID, _ := res.LastInsertId()
	perms := make(map[string]string)
	for rootID, rawPerm := range req.Permissions {
		rootID = strings.TrimSpace(rootID)
		if rootID == "" {
			continue
		}
		perm, ok := normalizeMountPerm(rawPerm)
		if !ok {
			continue
		}
		_, _ = s.db.Exec(
			`INSERT INTO user_mount_permissions (user_id, root_id, permission)
			 VALUES (?, ?, ?)
			 ON CONFLICT(user_id, root_id) DO UPDATE SET permission = excluded.permission`,
			userID,
			rootID,
			perm,
		)
		perms[rootID] = perm
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"user": ManagedUser{
			ID:          userID,
			Username:    username,
			Role:        role,
			TOTPEnabled: false,
			CreatedAt:   now,
			Permissions: perms,
		},
	})
}

type updateUserRequest struct {
	Role     *string `json:"role"`
	Password *string `json:"password"`
}

func (s *Service) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := UserFromContext(r.Context())
	targetID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || targetID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 사용자 ID가 아닙니다.")
		return
	}

	var currentRole string
	if err := s.db.QueryRow(`SELECT role FROM users WHERE id = ?`, targetID).Scan(&currentRole); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "사용자를 찾을 수 없습니다.")
		return
	}

	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}

	if req.Role != nil {
		newRole, ok := normalizeRole(*req.Role)
		if !ok {
			httputil.WriteError(w, http.StatusBadRequest, "역할은 admin 또는 user여야 합니다.")
			return
		}
		if targetID == actor.ID && newRole != "admin" {
			httputil.WriteError(w, http.StatusBadRequest, "현재 로그인된 자신의 관리자 권한은 해제할 수 없습니다.")
			return
		}
		if currentRole == "admin" && newRole != "admin" {
			admins, err := s.countAdmins()
			if err == nil && admins <= 1 {
				httputil.WriteError(w, http.StatusBadRequest, "최소 1명의 관리자 계정이 유지되어야 합니다.")
				return
			}
		}
		if _, err := s.db.Exec(`UPDATE users SET role = ? WHERE id = ?`, newRole, targetID); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "역할 변경에 실패했습니다.")
			return
		}
	}

	if req.Password != nil && *req.Password != "" {
		if len(*req.Password) < 8 {
			httputil.WriteError(w, http.StatusBadRequest, "새 비밀번호는 8자 이상이어야 합니다.")
			return
		}
		hash, err := HashPassword(*req.Password)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "비밀번호 해시 생성에 실패했습니다.")
			return
		}
		if _, err := s.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, targetID); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "비밀번호 초기화에 실패했습니다.")
			return
		}
		// Revoke existing sessions for the reset user so they re-authenticate.
		if targetID != actor.ID {
			_, _ = s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, targetID)
		}
	}

	s.invalidateAuthCaches()
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type setPermissionsRequest struct {
	Permissions map[string]string `json:"permissions"`
}

func (s *Service) handleSetUserPermissions(w http.ResponseWriter, r *http.Request) {
	targetID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || targetID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 사용자 ID가 아닙니다.")
		return
	}

	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE id = ?`, targetID).Scan(&exists); err != nil || exists == 0 {
		httputil.WriteError(w, http.StatusNotFound, "사용자를 찾을 수 없습니다.")
		return
	}

	var req setPermissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}

	tx, err := s.db.Begin()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "권한 저장에 실패했습니다.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM user_mount_permissions WHERE user_id = ?`, targetID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "권한 초기화에 실패했습니다.")
		return
	}

	for rootID, rawPerm := range req.Permissions {
		rootID = strings.TrimSpace(rootID)
		if rootID == "" {
			continue
		}
		perm, ok := normalizeMountPerm(rawPerm)
		if !ok {
			httputil.WriteError(w, http.StatusBadRequest, "권한 값은 rw, ro, none 중 하나여야 합니다.")
			return
		}
		if _, err := tx.Exec(
			`INSERT INTO user_mount_permissions (user_id, root_id, permission) VALUES (?, ?, ?)`,
			targetID,
			rootID,
			perm,
		); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "권한 저장에 실패했습니다.")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "권한 저장 커밋에 실패했습니다.")
		return
	}

	s.invalidateAuthCaches()
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"permissions": s.userPermissionsMap(targetID),
	})
}

func (s *Service) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := UserFromContext(r.Context())
	targetID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || targetID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "유효한 사용자 ID가 아닙니다.")
		return
	}
	if targetID == actor.ID {
		httputil.WriteError(w, http.StatusBadRequest, "현재 로그인된 자신의 계정은 삭제할 수 없습니다.")
		return
	}

	var targetRole string
	if err := s.db.QueryRow(`SELECT role FROM users WHERE id = ?`, targetID).Scan(&targetRole); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "사용자를 찾을 수 없습니다.")
		return
	}
	if targetRole == "admin" {
		admins, err := s.countAdmins()
		if err == nil && admins <= 1 {
			httputil.WriteError(w, http.StatusBadRequest, "마지막 관리자 계정은 삭제할 수 없습니다.")
			return
		}
	}

	if _, err := s.db.Exec(`DELETE FROM users WHERE id = ?`, targetID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "사용자 삭제에 실패했습니다.")
		return
	}
	s.invalidateAuthCaches()
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
