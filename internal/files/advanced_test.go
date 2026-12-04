package files

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"personal-server/internal/config"
)

func TestAdvancedSearchRecycleCopyExtractStat(t *testing.T) {
	rootDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	subDir := filepath.Join(rootDir, "docs")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "report.txt"), []byte("hello world"), 0o644); err != nil {
		t.Fatalf("write report: %v", err)
	}

	// Create sample zip
	zipPath := filepath.Join(rootDir, "pack.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(zf)
	fw, _ := zw.Create("nested/inside.txt")
	_, _ = fw.Write([]byte("zip content"))
	_ = zw.Close()
	_ = zf.Close()

	jail := NewJail([]config.MountRoot{{ID: "main", Name: "Main", Path: rootDir}})
	h := NewHandler(jail, t.TempDir())
	r := h.Routes("private")

	// 1. Recursive search
	searchRec := httptest.NewRecorder()
	r.ServeHTTP(searchRec, httptest.NewRequest(http.MethodGet, "/search?root=main&q=report&kind=code", nil))
	if searchRec.Code != http.StatusOK {
		t.Fatalf("search failed: %d %s", searchRec.Code, searchRec.Body.String())
	}
	var searchResp struct {
		Entries []Entry `json:"entries"`
	}
	_ = json.Unmarshal(searchRec.Body.Bytes(), &searchResp)
	if len(searchResp.Entries) != 1 || searchResp.Entries[0].RelPath != "docs/report.txt" {
		t.Fatalf("unexpected search hits: %+v", searchResp.Entries)
	}

	// 2. Copy file into same dir -> creates unique copy
	copyBody, _ := json.Marshal(map[string]string{
		"fromRootId": "main",
		"fromRel":    "docs/report.txt",
		"toRootId":   "main",
		"toDirRel":   "docs",
	})
	copyRec := httptest.NewRecorder()
	r.ServeHTTP(copyRec, httptest.NewRequest(http.MethodPost, "/copy", bytes.NewReader(copyBody)))
	if copyRec.Code != http.StatusOK {
		t.Fatalf("copy failed: %d %s", copyRec.Code, copyRec.Body.String())
	}

	// 3. Extract zip
	extBody, _ := json.Marshal(map[string]string{
		"rootId":  "main",
		"relPath": "pack.zip",
	})
	extRec := httptest.NewRecorder()
	r.ServeHTTP(extRec, httptest.NewRequest(http.MethodPost, "/extract", bytes.NewReader(extBody)))
	if extRec.Code != http.StatusOK {
		t.Fatalf("extract failed: %d %s", extRec.Code, extRec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(rootDir, "pack", "nested", "inside.txt")); err != nil {
		t.Fatalf("expected extracted file: %v", err)
	}

	// 4. Stat directory
	statRec := httptest.NewRecorder()
	r.ServeHTTP(statRec, httptest.NewRequest(http.MethodGet, "/stat?root=main&path=docs", nil))
	if statRec.Code != http.StatusOK {
		t.Fatalf("stat failed: %d %s", statRec.Code, statRec.Body.String())
	}
	var statResp struct {
		FileCount int   `json:"fileCount"`
		Total     int64 `json:"totalBytes"`
	}
	_ = json.Unmarshal(statRec.Body.Bytes(), &statResp)
	if statResp.FileCount != 2 || statResp.Total == 0 {
		t.Fatalf("unexpected stat: %+v", statResp)
	}

	// 5. Soft-delete to #recycle -> Restore -> Empty
	delBody, _ := json.Marshal(map[string]any{
		"rootId":  "main",
		"relPath": "docs/report.txt",
	})
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, httptest.NewRequest(http.MethodPost, "/delete", bytes.NewReader(delBody)))
	if delRec.Code != http.StatusOK {
		t.Fatalf("delete failed: %d %s", delRec.Code, delRec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(rootDir, "#recycle", "report.txt")); err != nil {
		t.Fatalf("expected file in #recycle: %v", err)
	}

	restoreBody, _ := json.Marshal(map[string]string{
		"rootId":  "main",
		"relPath": "#recycle/report.txt",
	})
	restoreRec := httptest.NewRecorder()
	r.ServeHTTP(restoreRec, httptest.NewRequest(http.MethodPost, "/recycle/restore", bytes.NewReader(restoreBody)))
	if restoreRec.Code != http.StatusOK {
		t.Fatalf("restore failed: %d %s", restoreRec.Code, restoreRec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(rootDir, "docs", "report.txt")); err != nil {
		t.Fatalf("expected restored file: %v", err)
	}

	emptyBody, _ := json.Marshal(map[string]string{"rootId": "main"})
	emptyRec := httptest.NewRecorder()
	r.ServeHTTP(emptyRec, httptest.NewRequest(http.MethodPost, "/recycle/empty", bytes.NewReader(emptyBody)))
	if emptyRec.Code != http.StatusOK {
		t.Fatalf("empty recycle failed: %d %s", emptyRec.Code, emptyRec.Body.String())
	}
}
