package workspace

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/auth"
	"personal-server/internal/httputil"
)

type QuickNote struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Kind      string `json:"kind"` // "note" | "clip" | "link"
	Pinned    bool   `json:"pinned"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type ServiceBookmark struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Category    string `json:"category"`
	IconColor   string `json:"iconColor"`
	SortOrder   int    `json:"sortOrder"`
	CreatedAt   int64  `json:"createdAt"`
}

type Service struct {
	db *sql.DB
}

func NewService(conn *sql.DB) *Service {
	return &Service{db: conn}
}

func (s *Service) NoteRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", s.handleListNotes)
	r.Post("/", s.handleCreateNote)
	r.Patch("/{id}", s.handleUpdateNote)
	r.Delete("/{id}", s.handleDeleteNote)
	return r
}

func (s *Service) BookmarkRoutes(requireAdmin func(http.Handler) http.Handler) chi.Router {
	r := chi.NewRouter()
	r.Get("/", s.handleListBookmarks)
	r.Group(func(admin chi.Router) {
		if requireAdmin != nil {
			admin.Use(requireAdmin)
		}
		admin.Post("/", s.handleCreateBookmark)
		admin.Patch("/{id}", s.handleUpdateBookmark)
		admin.Delete("/{id}", s.handleDeleteBookmark)
	})
	return r
}

func normalizeNoteKind(kind, content string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "note", "clip", "link":
		return strings.ToLower(strings.TrimSpace(kind))
	}
	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		return "link"
	}
	return "clip"
}

func (s *Service) handleListNotes(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	rows, err := s.db.Query(
		`SELECT id, title, content, kind, pinned, created_at, updated_at
		 FROM quick_notes
		 WHERE user_id = ?
		 ORDER BY pinned DESC, updated_at DESC, id DESC`,
		u.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "메모 목록을 불러오지 못했습니다.")
		return
	}
	defer func() { _ = rows.Close() }()

	items := make([]QuickNote, 0)
	for rows.Next() {
		var it QuickNote
		var pinnedInt int
		if err := rows.Scan(&it.ID, &it.Title, &it.Content, &it.Kind, &pinnedInt, &it.CreatedAt, &it.UpdatedAt); err != nil {
			continue
		}
		it.Pinned = pinnedInt == 1
		items = append(items, it)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"notes": items})
}

func (s *Service) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		Kind    string `json:"kind"`
		Pinned  bool   `json:"pinned"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		httputil.WriteError(w, http.StatusBadRequest, "내용을 입력하세요.")
		return
	}
	if len(content) > 65536 {
		httputil.WriteError(w, http.StatusBadRequest, "메모는 최대 64KB까지 저장할 수 있습니다.")
		return
	}
	kind := normalizeNoteKind(req.Kind, content)
	title := strings.TrimSpace(req.Title)
	pinnedInt := 0
	if req.Pinned {
		pinnedInt = 1
	}
	now := time.Now().Unix()
	res, err := s.db.Exec(
		`INSERT INTO quick_notes (user_id, title, content, kind, pinned, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.ID, title, content, kind, pinnedInt, now, now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "메모 저장에 실패했습니다.")
		return
	}
	id, _ := res.LastInsertId()
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"note": QuickNote{
			ID:        id,
			Title:     title,
			Content:   content,
			Kind:      kind,
			Pinned:    req.Pinned,
			CreatedAt: now,
			UpdatedAt: now,
		},
	})
}

func (s *Service) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 메모 ID입니다.")
		return
	}
	var req struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
		Kind    *string `json:"kind"`
		Pinned  *bool   `json:"pinned"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
		return
	}
	var cur QuickNote
	var pinnedInt int
	err = s.db.QueryRow(
		`SELECT id, title, content, kind, pinned, created_at, updated_at
		 FROM quick_notes WHERE id = ? AND user_id = ?`,
		id, u.ID,
	).Scan(&cur.ID, &cur.Title, &cur.Content, &cur.Kind, &pinnedInt, &cur.CreatedAt, &cur.UpdatedAt)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "메모를 찾을 수 없습니다.")
		return
	}
	cur.Pinned = pinnedInt == 1
	if req.Title != nil {
		cur.Title = strings.TrimSpace(*req.Title)
	}
	if req.Content != nil {
		trimmed := strings.TrimSpace(*req.Content)
		if trimmed == "" {
			httputil.WriteError(w, http.StatusBadRequest, "내용을 비워둘 수 없습니다.")
			return
		}
		cur.Content = trimmed
	}
	if req.Kind != nil {
		cur.Kind = normalizeNoteKind(*req.Kind, cur.Content)
	}
	if req.Pinned != nil {
		cur.Pinned = *req.Pinned
	}
	cur.UpdatedAt = time.Now().Unix()
	nextPinned := 0
	if cur.Pinned {
		nextPinned = 1
	}
	_, err = s.db.Exec(
		`UPDATE quick_notes SET title = ?, content = ?, kind = ?, pinned = ?, updated_at = ?
		 WHERE id = ? AND user_id = ?`,
		cur.Title, cur.Content, cur.Kind, nextPinned, cur.UpdatedAt, id, u.ID,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "메모 수정에 실패했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"note": cur})
}

func (s *Service) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "로그인이 필요합니다.")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 메모 ID입니다.")
		return
	}
	_, _ = s.db.Exec(`DELETE FROM quick_notes WHERE id = ? AND user_id = ?`, id, u.ID)
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func validateBookmarkURL(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Host == "" {
		return "", false
	}
	return trimmed, true
}

func (s *Service) handleListBookmarks(w http.ResponseWriter, _ *http.Request) {
	rows, err := s.db.Query(
		`SELECT id, name, url, description, category, icon_color, sort_order, created_at
		 FROM service_bookmarks
		 ORDER BY category ASC, sort_order ASC, id ASC`,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "서비스 목록을 불러오지 못했습니다.")
		return
	}
	defer func() { _ = rows.Close() }()

	items := make([]ServiceBookmark, 0)
	for rows.Next() {
		var b ServiceBookmark
		if err := rows.Scan(&b.ID, &b.Name, &b.URL, &b.Description, &b.Category, &b.IconColor, &b.SortOrder, &b.CreatedAt); err != nil {
			continue
		}
		items = append(items, b)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"bookmarks": items})
}

func (s *Service) handleCreateBookmark(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		URL         string `json:"url"`
		Description string `json:"description"`
		Category    string `json:"category"`
		IconColor   string `json:"iconColor"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
		return
	}
	name := strings.TrimSpace(req.Name)
	cleanURL, ok := validateBookmarkURL(req.URL)
	if name == "" || !ok {
		httputil.WriteError(w, http.StatusBadRequest, "서비스 이름과 올바른 http(s) URL을 입력하세요.")
		return
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = "일반"
	}
	color := strings.TrimSpace(req.IconColor)
	if !strings.HasPrefix(color, "#") || (len(color) != 7 && len(color) != 4) {
		color = "#0086e5"
	}
	desc := strings.TrimSpace(req.Description)
	now := time.Now().Unix()
	res, err := s.db.Exec(
		`INSERT INTO service_bookmarks (name, url, description, category, icon_color, sort_order, created_at)
		 VALUES (?, ?, ?, ?, ?, 0, ?)`,
		name, cleanURL, desc, cat, color, now,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "서비스 등록에 실패했습니다.")
		return
	}
	id, _ := res.LastInsertId()
	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"bookmark": ServiceBookmark{
			ID:          id,
			Name:        name,
			URL:         cleanURL,
			Description: desc,
			Category:    cat,
			IconColor:   color,
			CreatedAt:   now,
		},
	})
}

func (s *Service) handleUpdateBookmark(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 서비스 ID입니다.")
		return
	}
	var req struct {
		Name        string `json:"name"`
		URL         string `json:"url"`
		Description string `json:"description"`
		Category    string `json:"category"`
		IconColor   string `json:"iconColor"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 요청입니다.")
		return
	}
	name := strings.TrimSpace(req.Name)
	cleanURL, ok := validateBookmarkURL(req.URL)
	if name == "" || !ok {
		httputil.WriteError(w, http.StatusBadRequest, "서비스 이름과 올바른 http(s) URL을 입력하세요.")
		return
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = "일반"
	}
	color := strings.TrimSpace(req.IconColor)
	if !strings.HasPrefix(color, "#") || (len(color) != 7 && len(color) != 4) {
		color = "#0086e5"
	}
	desc := strings.TrimSpace(req.Description)
	_, err = s.db.Exec(
		`UPDATE service_bookmarks SET name = ?, url = ?, description = ?, category = ?, icon_color = ? WHERE id = ?`,
		name, cleanURL, desc, cat, color, id,
	)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "서비스 수정에 실패했습니다.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"bookmark": ServiceBookmark{
			ID:          id,
			Name:        name,
			URL:         cleanURL,
			Description: desc,
			Category:    cat,
			IconColor:   color,
		},
	})
}

func (s *Service) handleDeleteBookmark(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "잘못된 서비스 ID입니다.")
		return
	}
	_, _ = s.db.Exec(`DELETE FROM service_bookmarks WHERE id = ?`, id)
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
