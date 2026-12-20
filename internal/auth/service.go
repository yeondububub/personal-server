package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/config"
	"personal-server/internal/httputil"
)

const sessionCookieName = "ps_session"

type contextKey string

const (
	userContextKey      contextKey = "auth_user"
	sessionIDContextKey contextKey = "auth_session_id"
)

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type SessionInfo struct {
	ID          string `json:"id"`
	IPAddress   string `json:"ipAddress"`
	UserAgent   string `json:"userAgent"`
	DeviceLabel string `json:"deviceLabel"`
	AccessTier  string `json:"accessTier"`
	CreatedAt   int64  `json:"createdAt"`
	LastSeenAt  int64  `json:"lastSeenAt"`
	ExpiresAt   int64  `json:"expiresAt"`
	IsCurrent   bool   `json:"isCurrent"`
}

type LoginHistoryEntry struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	IPAddress   string `json:"ipAddress"`
	UserAgent   string `json:"userAgent"`
	DeviceLabel string `json:"deviceLabel"`
	AccessTier  string `json:"accessTier"`
	Success     bool   `json:"success"`
	Reason      string `json:"reason"`
	CreatedAt   int64  `json:"createdAt"`
}

type cachedSessionEntry struct {
	user        User
	sessionID   string
	expiresAt   int64
	cachedUntil time.Time
}

type cachedPermsEntry struct {
	perms       map[string]string
	cachedUntil time.Time
}

const authCacheTTL = 30 * time.Second

type Service struct {
	db           *sql.DB
	cookieSecure bool
	sessionTTL   time.Duration
	limiter      *LoginLimiter
	bgOnce       sync.Once

	cacheMu      sync.RWMutex
	sessionCache map[string]cachedSessionEntry
	permCache    map[int64]cachedPermsEntry
}

func NewService(conn *sql.DB, cfg config.Config) (*Service, error) {
	svc := &Service{
		db:           conn,
		cookieSecure: cfg.Server.CookieSecure,
		sessionTTL:   time.Duration(cfg.Auth.SessionTTLHours) * time.Hour,
		limiter:      NewLoginLimiter(5, 5*time.Minute),
		sessionCache: make(map[string]cachedSessionEntry),
		permCache:    make(map[int64]cachedPermsEntry),
	}
	if err := svc.ensureInitialAdmin(cfg.Auth.InitialAdminUsername, cfg.Auth.InitialAdminPassword); err != nil {
		return nil, err
	}
	return svc, nil
}

func (s *Service) invalidateAuthCaches() {
	s.cacheMu.Lock()
	clear(s.sessionCache)
	clear(s.permCache)
	s.cacheMu.Unlock()
}

func (s *Service) CleanupExpiredSessions() {
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, time.Now().Unix())
	s.cacheMu.Lock()
	now := time.Now()
	nowUnix := now.Unix()
	for k, v := range s.sessionCache {
		if v.expiresAt <= nowUnix || now.After(v.cachedUntil) {
			delete(s.sessionCache, k)
		}
	}
	for k, v := range s.permCache {
		if now.After(v.cachedUntil) {
			delete(s.permCache, k)
		}
	}
	s.cacheMu.Unlock()
}

func (s *Service) StartBackground(ctx context.Context) {
	s.bgOnce.Do(func() {
		s.CleanupExpiredSessions()
		go func() {
			ticker := time.NewTicker(30 * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					s.CleanupExpiredSessions()
				}
			}
		}()
	})
}

func (s *Service) ensureInitialAdmin(username, password string) error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil
	}
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return errors.New("initial admin username and password must not be empty")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO users (username, password_hash, role, created_at) VALUES (?, ?, 'admin', ?)`,
		username,
		hash,
		time.Now().Unix(),
	)
	if err != nil {
		return fmt.Errorf("insert initial admin: %w", err)
	}
	return nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func generateSessionID() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userContextKey).(User)
	return u, ok
}

func sessionIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(sessionIDContextKey).(string)
	return id
}

func extractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if first != "" {
			return first
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func sanitizeUserAgent(r *http.Request) string {
	ua := strings.TrimSpace(r.UserAgent())
	if len(ua) > 300 {
		ua = ua[:300]
	}
	return ua
}

func parseDeviceLabel(ua string) string {
	lower := strings.ToLower(ua)
	if lower == "" {
		return "알 수 없는 기기"
	}

	browser := "브라우저"
	switch {
	case strings.Contains(lower, "edg/"):
		browser = "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		browser = "Opera"
	case strings.Contains(lower, "chrome/") && !strings.Contains(lower, "chromium"):
		browser = "Chrome"
	case strings.Contains(lower, "firefox/"):
		browser = "Firefox"
	case strings.Contains(lower, "safari/") && !strings.Contains(lower, "chrome"):
		browser = "Safari"
	case strings.Contains(lower, "curl/"):
		return "curl"
	}

	osName := ""
	switch {
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad"):
		osName = "iOS"
	case strings.Contains(lower, "android"):
		osName = "Android"
	case strings.Contains(lower, "mac os x") || strings.Contains(lower, "macintosh"):
		osName = "macOS"
	case strings.Contains(lower, "windows"):
		osName = "Windows"
	case strings.Contains(lower, "linux"):
		osName = "Linux"
	}

	if osName == "" {
		return browser
	}
	return browser + " · " + osName
}

func (s *Service) recordLoginHistory(username string, userID *int64, r *http.Request, accessTier string, success bool, reason string) {
	successInt := 0
	if success {
		successInt = 1
	}
	var uid any
	if userID != nil {
		uid = *userID
	}
	_, _ = s.db.Exec(
		`INSERT INTO login_history (username, user_id, ip_address, user_agent, access_tier, success, reason, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		strings.TrimSpace(username),
		uid,
		extractClientIP(r),
		sanitizeUserAgent(r),
		accessTier,
		successInt,
		reason,
		time.Now().Unix(),
	)
	_, _ = s.db.Exec(
		`DELETE FROM login_history
		 WHERE id NOT IN (SELECT id FROM login_history ORDER BY created_at DESC, id DESC LIMIT 200)`,
	)
}

func (s *Service) authenticateWithSession(r *http.Request) (User, string, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return User{}, "", errors.New("missing session")
	}
	nowTime := time.Now()
	now := nowTime.Unix()
	tokenHash := hashToken(cookie.Value)

	s.cacheMu.RLock()
	cached, ok := s.sessionCache[tokenHash]
	s.cacheMu.RUnlock()
	if ok && cached.expiresAt > now && nowTime.Before(cached.cachedUntil) {
		return cached.user, cached.sessionID, nil
	}

	var u User
	var sessionID string
	var lastSeen int64
	var expiresAt int64
	err = s.db.QueryRow(
		`SELECT u.id, u.username, u.role, s.id, s.last_seen_at, s.expires_at
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = ? AND s.expires_at > ?`,
		tokenHash,
		now,
	).Scan(&u.ID, &u.Username, &u.Role, &sessionID, &lastSeen, &expiresAt)
	if err != nil {
		return User{}, "", errors.New("invalid or expired session")
	}
	if u.Role == "" {
		u.Role = "admin"
	}
	if now-lastSeen >= 60 {
		_, _ = s.db.Exec(`UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, now, tokenHash)
	}

	s.cacheMu.Lock()
	if len(s.sessionCache) > 512 {
		clear(s.sessionCache)
	}
	s.sessionCache[tokenHash] = cachedSessionEntry{
		user:        u,
		sessionID:   sessionID,
		expiresAt:   expiresAt,
		cachedUntil: nowTime.Add(authCacheTTL),
	}
	s.cacheMu.Unlock()

	return u, sessionID, nil
}

func (s *Service) AuthenticateRequest(r *http.Request) (User, error) {
	u, _, err := s.authenticateWithSession(r)
	return u, err
}

func (s *Service) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, sessionID, err := s.authenticateWithSession(r)
		if err != nil {
			httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
			return
		}
		ctx := context.WithValue(r.Context(), userContextKey, u)
		ctx = context.WithValue(ctx, sessionIDContextKey, sessionID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Service) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := UserFromContext(r.Context())
		if !ok {
			httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
			return
		}
		if u.Role != "admin" {
			httputil.WriteError(w, http.StatusForbidden, "관리자 권한이 필요합니다.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	TOTPCode string `json:"totpCode"`
}

func (s *Service) HandleLogin(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allowed, retryAfter := s.limiter.Allow(r)
		if !allowed {
			secs := int(math.Ceil(retryAfter.Seconds()))
			s.recordLoginHistory("", nil, r, accessTier, false, "로그인 시도 제한 초과")
			httputil.WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("로그인 시도가 너무 많습니다. %d초 후 다시 시도하세요.", secs))
			return
		}

		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
			return
		}

		trimmedUser := strings.TrimSpace(req.Username)
		var user User
		var pwHash string
		var totpSecret string
		var totpEnabledInt int
		err := s.db.QueryRow(
			`SELECT id, username, role, password_hash, totp_secret, totp_enabled FROM users WHERE username = ?`,
			trimmedUser,
		).Scan(&user.ID, &user.Username, &user.Role, &pwHash, &totpSecret, &totpEnabledInt)
		if user.Role == "" {
			user.Role = "admin"
		}
		if err != nil {
			s.limiter.RecordFailure(r)
			s.recordLoginHistory(trimmedUser, nil, r, accessTier, false, "계정 또는 비밀번호 불일치")
			httputil.WriteError(w, http.StatusUnauthorized, "아이디 또는 비밀번호가 올바르지 않습니다.")
			return
		}

		ok, err := VerifyPassword(req.Password, pwHash)
		if err != nil || !ok {
			s.limiter.RecordFailure(r)
			s.recordLoginHistory(user.Username, &user.ID, r, accessTier, false, "비밀번호 불일치")
			httputil.WriteError(w, http.StatusUnauthorized, "아이디 또는 비밀번호가 올바르지 않습니다.")
			return
		}

		if totpEnabledInt == 1 && totpSecret != "" {
			if strings.TrimSpace(req.TOTPCode) == "" {
				httputil.WriteJSON(w, http.StatusOK, map[string]any{
					"authenticated": false,
					"totpRequired":  true,
					"accessTier":    accessTier,
					"user":          nil,
				})
				return
			}
			if !ValidateTOTPCode(totpSecret, req.TOTPCode, time.Now()) {
				s.limiter.RecordFailure(r)
				s.recordLoginHistory(user.Username, &user.ID, r, accessTier, false, "2단계 인증 코드 불일치")
				httputil.WriteError(w, http.StatusUnauthorized, "2단계 인증 코드가 올바르지 않습니다.")
				return
			}
		}

		s.limiter.Reset(r)
		now := time.Now()
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix())

		rawToken, err := generateSessionToken()
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "세션 생성에 실패했습니다.")
			return
		}
		sessionID, err := generateSessionID()
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "세션 ID 생성에 실패했습니다.")
			return
		}
		expiresAt := now.Add(s.sessionTTL)
		if _, err := s.db.Exec(
			`INSERT INTO sessions (token_hash, id, user_id, ip_address, user_agent, access_tier, last_seen_at, expires_at, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			hashToken(rawToken),
			sessionID,
			user.ID,
			extractClientIP(r),
			sanitizeUserAgent(r),
			accessTier,
			now.Unix(),
			expiresAt.Unix(),
			now.Unix(),
		); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "세션 저장에 실패했습니다.")
			return
		}

		s.recordLoginHistory(user.Username, &user.ID, r, accessTier, true, "")

		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookieName,
			Value:    rawToken,
			Path:     "/",
			HttpOnly: true,
			Secure:   s.cookieSecure,
			SameSite: http.SameSiteStrictMode,
			Expires:  expiresAt,
		})

		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"authenticated": true,
			"accessTier":    accessTier,
			"user":          user,
		})
	}
}

func (s *Service) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" {
		th := hashToken(cookie.Value)
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, th)
		s.cacheMu.Lock()
		delete(s.sessionCache, th)
		s.cacheMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) HandleMe(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.AuthenticateRequest(r)
		if err != nil {
			httputil.WriteJSON(w, http.StatusOK, map[string]any{
				"authenticated": false,
				"accessTier":    accessTier,
				"user":          nil,
			})
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"authenticated": true,
			"accessTier":    accessTier,
			"user":          u,
		})
	}
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (s *Service) HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}
	if len(req.NewPassword) < 8 {
		httputil.WriteError(w, http.StatusBadRequest, "새 비밀번호는 8자 이상이어야 합니다.")
		return
	}

	var currentHash string
	if err := s.db.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, u.ID).Scan(&currentHash); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "계정 정보를 읽을 수 없습니다.")
		return
	}
	valid, err := VerifyPassword(req.CurrentPassword, currentHash)
	if err != nil || !valid {
		httputil.WriteError(w, http.StatusBadRequest, "현재 비밀번호가 일치하지 않습니다.")
		return
	}

	newHash, err := HashPassword(req.NewPassword)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "비밀번호 해싱에 실패했습니다.")
		return
	}
	if _, err := s.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, newHash, u.ID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "비밀번호 변경에 실패했습니다.")
		return
	}
	s.invalidateAuthCaches()
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) HandleListSessions(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	currentID := sessionIDFromContext(r.Context())
	now := time.Now().Unix()
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now)

	rows, err := s.db.Query(
		`SELECT id, ip_address, user_agent, access_tier, created_at, last_seen_at, expires_at
		 FROM sessions
		 WHERE user_id = ? AND expires_at > ?
		 ORDER BY last_seen_at DESC, created_at DESC`,
		u.ID,
		now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "세션 목록을 불러오지 못했습니다.")
		return
	}
	defer func() { _ = rows.Close() }()

	items := make([]SessionInfo, 0)
	for rows.Next() {
		var it SessionInfo
		if err := rows.Scan(&it.ID, &it.IPAddress, &it.UserAgent, &it.AccessTier, &it.CreatedAt, &it.LastSeenAt, &it.ExpiresAt); err != nil {
			continue
		}
		it.DeviceLabel = parseDeviceLabel(it.UserAgent)
		it.IsCurrent = it.ID == currentID
		items = append(items, it)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"sessions": items,
	})
}

func (s *Service) HandleRevokeSession(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	targetID := strings.TrimSpace(chi.URLParam(r, "id"))
	if targetID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "세션 ID가 필요합니다.")
		return
	}
	res, err := s.db.Exec(`DELETE FROM sessions WHERE id = ? AND user_id = ?`, targetID, u.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "세션 종료에 실패했습니다.")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		httputil.WriteError(w, http.StatusNotFound, "세션을 찾을 수 없습니다.")
		return
	}
	s.invalidateAuthCaches()
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"revokedSelf": targetID == sessionIDFromContext(r.Context()),
	})
}

func (s *Service) HandleRevokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	currentID := sessionIDFromContext(r.Context())
	res, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ? AND id != ?`, u.ID, currentID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "다른 세션 종료에 실패했습니다.")
		return
	}
	affected, _ := res.RowsAffected()
	s.invalidateAuthCaches()
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"revokedCount": affected,
	})
}

func (s *Service) HandleLoginHistory(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	var (
		rows *sql.Rows
		err  error
	)
	if u.Role == "admin" {
		rows, err = s.db.Query(
			`SELECT id, username, ip_address, user_agent, access_tier, success, reason, created_at
			 FROM login_history
			 ORDER BY created_at DESC, id DESC
			 LIMIT 50`,
		)
	} else {
		rows, err = s.db.Query(
			`SELECT id, username, ip_address, user_agent, access_tier, success, reason, created_at
			 FROM login_history
			 WHERE user_id = ?
			 ORDER BY created_at DESC, id DESC
			 LIMIT 50`,
			u.ID,
		)
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "로그인 이력을 불러오지 못했습니다.")
		return
	}
	defer func() { _ = rows.Close() }()

	items := make([]LoginHistoryEntry, 0)
	for rows.Next() {
		var it LoginHistoryEntry
		var successInt int
		if err := rows.Scan(&it.ID, &it.Username, &it.IPAddress, &it.UserAgent, &it.AccessTier, &successInt, &it.Reason, &it.CreatedAt); err != nil {
			continue
		}
		it.Success = successInt == 1
		it.DeviceLabel = parseDeviceLabel(it.UserAgent)
		items = append(items, it)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"history": items,
	})
}

func (s *Service) HandleTOTPStatus(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	var enabledInt int
	if err := s.db.QueryRow(`SELECT totp_enabled FROM users WHERE id = ?`, u.ID).Scan(&enabledInt); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "2단계 인증 상태를 읽지 못했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{
		"enabled": enabledInt == 1,
	})
}

func (s *Service) HandleTOTPSetup(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	secret, err := GenerateTOTPSecret()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "2단계 인증 키 생성에 실패했습니다.")
		return
	}
	if _, err := s.db.Exec(`UPDATE users SET totp_pending_secret = ? WHERE id = ?`, secret, u.ID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "2단계 인증 준비 저장에 실패했습니다.")
		return
	}

	issuer := "Personal Server"
	var siteTitle string
	if err := s.db.QueryRow(`SELECT value FROM app_settings WHERE key = 'site_title'`).Scan(&siteTitle); err == nil && strings.TrimSpace(siteTitle) != "" {
		issuer = strings.TrimSpace(siteTitle)
	}

	uri := BuildOTPAuthURI(issuer, u.Username, secret)
	qrSVG, err := GenerateQRSVG(uri)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "QR 코드 생성에 실패했습니다.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{
		"secret":     secret,
		"otpauthUri": uri,
		"qrSvg":      qrSVG,
	})
}

func (s *Service) HandleTOTPEnable(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}
	var pending string
	if err := s.db.QueryRow(`SELECT totp_pending_secret FROM users WHERE id = ?`, u.ID).Scan(&pending); err != nil || pending == "" {
		httputil.WriteError(w, http.StatusBadRequest, "먼저 2단계 인증 설정을 시작하세요.")
		return
	}
	if !ValidateTOTPCode(pending, req.Code, time.Now()) {
		httputil.WriteError(w, http.StatusBadRequest, "인증 코드가 일치하지 않습니다. 앱의 6자리 코드를 다시 확인하세요.")
		return
	}
	if _, err := s.db.Exec(
		`UPDATE users SET totp_secret = ?, totp_pending_secret = '', totp_enabled = 1 WHERE id = ?`,
		pending,
		u.ID,
	); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "2단계 인증 활성화에 실패했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{
		"enabled": true,
	})
}

func (s *Service) HandleTOTPDisable(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	var req struct {
		CurrentPassword string `json:"currentPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청 형식입니다.")
		return
	}
	var currentHash string
	if err := s.db.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, u.ID).Scan(&currentHash); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "계정 정보를 읽을 수 없습니다.")
		return
	}
	valid, err := VerifyPassword(req.CurrentPassword, currentHash)
	if err != nil || !valid {
		httputil.WriteError(w, http.StatusBadRequest, "현재 비밀번호가 일치하지 않습니다.")
		return
	}
	if _, err := s.db.Exec(
		`UPDATE users SET totp_secret = '', totp_pending_secret = '', totp_enabled = 0 WHERE id = ?`,
		u.ID,
	); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "2단계 인증 해제에 실패했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{
		"enabled": false,
	})
}
