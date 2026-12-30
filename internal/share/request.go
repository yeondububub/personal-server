package share

import (
	"crypto/hmac"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/auth"
	"personal-server/internal/httputil"
)

type FileRequestItem struct {
	Token       string `json:"token"`
	RootID      string `json:"rootId"`
	RelPath     string `json:"relPath"`
	Title       string `json:"title"`
	HasPassword bool   `json:"hasPassword"`
	MaxBytes    int64  `json:"maxBytes"`
	ExpiresAt   int64  `json:"expiresAt"`
	UploadCount int    `json:"uploadCount"`
	CreatedAt   int64  `json:"createdAt"`
}

type fileRequestRecord struct {
	Token        string
	RootID       string
	RelPath      string
	Title        string
	PasswordHash string
	MaxBytes     int64
	ExpiresAt    int64
	UploadCount  int
}

func requestCookieName(token string) string {
	return "ps_req_" + token
}

func (h *Handler) canWriteRoot(r *http.Request, rootID, accessTier string) bool {
	if err := h.jail.CheckWritable(rootID, accessTier); err != nil {
		return false
	}
	if h.permChecker != nil {
		canRead, canWrite := h.permChecker(r, rootID)
		return canRead && canWrite
	}
	return true
}

func (h *Handler) PublicRequestRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{token}", h.handlePublicRequestInfo)
	r.Post("/{token}/unlock", h.handlePublicRequestUnlock)
	r.Post("/{token}/upload", h.handlePublicRequestUpload)
	return r
}

func (h *Handler) handleListRequests(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := h.db.Query(
			`SELECT token, root_id, rel_path, title, password_hash, max_bytes, expires_at, upload_count, created_at
			 FROM file_requests
			 ORDER BY created_at DESC`,
		)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "파일 요청 목록을 불러오지 못했습니다.")
			return
		}
		defer func() { _ = rows.Close() }()

		items := make([]FileRequestItem, 0)
		for rows.Next() {
			var it FileRequestItem
			var pwHash string
			if err := rows.Scan(&it.Token, &it.RootID, &it.RelPath, &it.Title, &pwHash, &it.MaxBytes, &it.ExpiresAt, &it.UploadCount, &it.CreatedAt); err != nil {
				continue
			}
			if !h.canReadRoot(r, it.RootID, accessTier) {
				continue
			}
			it.HasPassword = pwHash != ""
			items = append(items, it)
		}

		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"requests":      items,
			"publicBaseUrl": h.publicBaseURL,
		})
	}
}

func (h *Handler) handleCreateRequest(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RootID       string `json:"rootId"`
			RelPath      string `json:"relPath"`
			Title        string `json:"title"`
			Password     string `json:"password"`
			ExpiresHours int    `json:"expiresHours"`
			MaxMB        int64  `json:"maxMB"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
			return
		}
		if req.ExpiresHours <= 0 {
			req.ExpiresHours = 72
		}
		if req.ExpiresHours > 24*90 {
			req.ExpiresHours = 24 * 90
		}
		if req.MaxMB < 0 {
			req.MaxMB = 0
		}
		if req.MaxMB > 4096 {
			req.MaxMB = 4096
		}
		if !h.canWriteRoot(r, req.RootID, accessTier) {
			httputil.WriteError(w, http.StatusForbidden, "이 공유 폴더에 쓰기 권한이 없습니다.")
			return
		}

		realPath, cleanRel, err := h.jail.ResolveExistingForTier(req.RootID, req.RelPath, accessTier)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		st, err := os.Stat(realPath)
		if err != nil || !st.IsDir() {
			httputil.WriteError(w, http.StatusBadRequest, "파일 요청 링크는 폴더에만 생성할 수 있습니다.")
			return
		}

		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = st.Name() + " 파일 업로드 요청"
		}

		var pwHash string
		if strings.TrimSpace(req.Password) != "" {
			pwHash, err = auth.HashPassword(req.Password)
			if err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "비밀번호 해싱 실패")
				return
			}
		}

		token, err := generateShareToken()
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "토큰 생성 실패")
			return
		}
		now := time.Now()
		expiresAt := now.Add(time.Duration(req.ExpiresHours) * time.Hour).Unix()
		maxBytes := req.MaxMB * 1024 * 1024

		_, err = h.db.Exec(
			`INSERT INTO file_requests (token, root_id, rel_path, title, password_hash, max_bytes, expires_at, upload_count, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?)`,
			token, req.RootID, cleanRel, title, pwHash, maxBytes, expiresAt, now.Unix(),
		)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "파일 요청 링크 저장 실패")
			return
		}

		httputil.WriteJSON(w, http.StatusCreated, map[string]any{
			"request": FileRequestItem{
				Token:       token,
				RootID:      req.RootID,
				RelPath:     cleanRel,
				Title:       title,
				HasPassword: pwHash != "",
				MaxBytes:    maxBytes,
				ExpiresAt:   expiresAt,
				UploadCount: 0,
				CreatedAt:   now.Unix(),
			},
			"publicBaseUrl": h.publicBaseURL,
		})
	}
}

func (h *Handler) handleDeleteRequest(accessTier string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := chi.URLParam(r, "token")
		var rootID string
		if err := h.db.QueryRow(`SELECT root_id FROM file_requests WHERE token = ?`, token).Scan(&rootID); err == nil {
			if !h.canWriteRoot(r, rootID, accessTier) {
				httputil.WriteError(w, http.StatusForbidden, "이 파일 요청 링크를 삭제할 권한이 없습니다.")
				return
			}
		}
		_, _ = h.db.Exec(`DELETE FROM file_requests WHERE token = ?`, token)
		httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

func (h *Handler) lookupValidRequest(token string) (fileRequestRecord, error) {
	var rec fileRequestRecord
	err := h.db.QueryRow(
		`SELECT token, root_id, rel_path, title, password_hash, max_bytes, expires_at, upload_count
		 FROM file_requests
		 WHERE token = ? AND expires_at > ?`,
		token, time.Now().Unix(),
	).Scan(&rec.Token, &rec.RootID, &rec.RelPath, &rec.Title, &rec.PasswordHash, &rec.MaxBytes, &rec.ExpiresAt, &rec.UploadCount)
	return rec, err
}

func (h *Handler) isRequestUnlocked(r *http.Request, rec fileRequestRecord) bool {
	if rec.PasswordHash == "" {
		return true
	}
	c, err := r.Cookie(requestCookieName(rec.Token))
	if err != nil {
		return false
	}
	expected := h.signShareUnlock("req:"+rec.Token, rec.ExpiresAt)
	return hmac.Equal([]byte(c.Value), []byte(expected))
}

func (h *Handler) handlePublicRequestInfo(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	rec, err := h.lookupValidRequest(token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "만료되었거나 존재하지 않는 파일 요청 링크입니다.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "파일 요청 정보를 읽지 못했습니다.")
		return
	}

	if !h.isRequestUnlocked(r, rec) {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{
			"token":            rec.Token,
			"locked":           true,
			"requiresPassword": true,
			"title":            rec.Title,
			"expiresAt":        rec.ExpiresAt,
		})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"token":            rec.Token,
		"locked":           false,
		"requiresPassword": rec.PasswordHash != "",
		"title":            rec.Title,
		"maxBytes":         rec.MaxBytes,
		"expiresAt":        rec.ExpiresAt,
		"uploadCount":      rec.UploadCount,
	})
}

func (h *Handler) handlePublicRequestUnlock(w http.ResponseWriter, r *http.Request) {
	if h.limiter != nil {
		if allowed, retryAfter := h.limiter.Allow(r); !allowed {
			secs := int(math.Ceil(retryAfter.Seconds()))
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(secs))
			httputil.WriteError(w, http.StatusTooManyRequests, fmt.Sprintf("비밀번호 입력 시도가 너무 많습니다. %d초 후 다시 시도하세요.", secs))
			return
		}
	}

	token := chi.URLParam(r, "token")
	rec, err := h.lookupValidRequest(token)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "만료되었거나 존재하지 않는 파일 요청 링크입니다.")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
		return
	}
	if rec.PasswordHash != "" {
		ok, err := auth.VerifyPassword(req.Password, rec.PasswordHash)
		if err != nil || !ok {
			if h.limiter != nil {
				h.limiter.RecordFailure(r)
			}
			httputil.WriteError(w, http.StatusUnauthorized, "비밀번호가 일치하지 않습니다.")
			return
		}
	}
	if h.limiter != nil {
		h.limiter.Reset(r)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     requestCookieName(rec.Token),
		Value:    h.signShareUnlock("req:"+rec.Token, rec.ExpiresAt),
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(rec.ExpiresAt, 0),
	})
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func pickUniqueUploadPath(dirPath, fileName string) string {
	candidate := filepath.Join(dirPath, fileName)
	if _, err := os.Lstat(candidate); errors.Is(err, os.ErrNotExist) {
		return candidate
	}
	ext := filepath.Ext(fileName)
	stem := strings.TrimSuffix(fileName, ext)
	if stem == "" {
		stem = fileName
		ext = ""
	}
	for i := 2; i <= 999; i++ {
		next := filepath.Join(dirPath, fmt.Sprintf("%s (%d)%s", stem, i, ext))
		if _, err := os.Lstat(next); errors.Is(err, os.ErrNotExist) {
			return next
		}
	}
	return filepath.Join(dirPath, fmt.Sprintf("%s_%d%s", stem, time.Now().UnixNano(), ext))
}

func (h *Handler) handlePublicRequestUpload(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	rec, err := h.lookupValidRequest(token)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "만료되었거나 존재하지 않는 파일 요청 링크입니다.")
		return
	}
	if !h.isRequestUnlocked(r, rec) {
		httputil.WriteError(w, http.StatusForbidden, "비밀번호 인증이 필요합니다.")
		return
	}

	dirReal, _, err := h.jail.ResolveExisting(rec.RootID, rec.RelPath)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "대상 폴더를 찾을 수 없습니다.")
		return
	}
	st, err := os.Stat(dirReal)
	if err != nil || !st.IsDir() {
		httputil.WriteError(w, http.StatusBadRequest, "대상 경로가 폴더가 아닙니다.")
		return
	}

	maxPerFile := rec.MaxBytes
	if maxPerFile <= 0 {
		maxPerFile = 2 * 1024 * 1024 * 1024 // 2GB safety cap
	}
	const maxTotalStream int64 = 4 * 1024 * 1024 * 1024 // 4GB hard cap per upload request
	streamCap := maxPerFile*8 + (16 << 20)
	if streamCap <= 0 || streamCap > maxTotalStream {
		streamCap = maxTotalStream
	}
	r.Body = http.MaxBytesReader(w, r.Body, streamCap)

	mr, err := r.MultipartReader()
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "멀티파트 파일 업로드 요청이 아닙니다.")
		return
	}

	uploaded := make([]string, 0)
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				httputil.WriteError(w, http.StatusRequestEntityTooLarge, "업로드 요청 전체 크기가 허용 한도를 초과했습니다.")
				return
			}
			httputil.WriteError(w, http.StatusBadRequest, "업로드 스트림 읽기 오류")
			return
		}
		fileName := filepath.Base(strings.TrimSpace(part.FileName()))
		if fileName == "" || fileName == "." || fileName == ".." || strings.HasPrefix(fileName, ".") {
			_ = part.Close()
			continue
		}

		tmp, err := os.CreateTemp(dirReal, ".ps-upload-*")
		if err != nil {
			_ = part.Close()
			httputil.WriteError(w, http.StatusInternalServerError, "임시 파일 생성 실패")
			return
		}
		tmpName := tmp.Name()
		written, copyErr := io.Copy(tmp, io.LimitReader(part, maxPerFile+1))
		_ = tmp.Close()
		_ = part.Close()
		if copyErr != nil {
			_ = os.Remove(tmpName)
			var maxErr *http.MaxBytesError
			if errors.As(copyErr, &maxErr) {
				httputil.WriteError(w, http.StatusRequestEntityTooLarge, "업로드 요청 크기가 허용 한도를 초과했습니다.")
				return
			}
			httputil.WriteError(w, http.StatusInternalServerError, "파일 저장 중 오류가 발생했습니다.")
			return
		}
		if written > maxPerFile {
			_ = os.Remove(tmpName)
			httputil.WriteError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("파일 크기가 허용 한도(%d MB)를 초과했습니다.", maxPerFile/(1024*1024)))
			return
		}

		_ = os.Chmod(tmpName, 0o644)
		dstPath := pickUniqueUploadPath(dirReal, fileName)
		if err := os.Rename(tmpName, dstPath); err != nil {
			_ = os.Remove(tmpName)
			httputil.WriteError(w, http.StatusInternalServerError, "파일 이동에 실패했습니다.")
			return
		}
		uploaded = append(uploaded, filepath.Base(dstPath))
	}

	if len(uploaded) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "업로드할 파일을 선택하세요.")
		return
	}

	_, _ = h.db.Exec(`UPDATE file_requests SET upload_count = upload_count + ? WHERE token = ?`, len(uploaded), rec.Token)
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"ok":       true,
		"uploaded": uploaded,
	})
}
