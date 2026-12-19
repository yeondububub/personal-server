package workspace

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"personal-server/internal/db"
)

func TestBookmarkCRUD(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	svc := NewService(conn)
	r := svc.BookmarkRoutes(nil)

	body, _ := json.Marshal(map[string]string{
		"name":        "Uptime Kuma",
		"url":         "http://100.64.0.10:3001",
		"description": "서버 상태 모니터링",
		"category":    "모니터링",
		"iconColor":   "#16a34a",
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create bookmark failed: %d %s", rec.Code, rec.Body.String())
	}

	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list bookmarks failed: %d", listRec.Code)
	}
	var resp struct {
		Bookmarks []ServiceBookmark `json:"bookmarks"`
	}
	_ = json.Unmarshal(listRec.Body.Bytes(), &resp)
	if len(resp.Bookmarks) != 1 || resp.Bookmarks[0].Name != "Uptime Kuma" {
		t.Fatalf("unexpected bookmarks: %+v", resp.Bookmarks)
	}
}
