package files

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"personal-server/internal/config"
)

func TestHandleUsageAggregatesFoldersAndTopFiles(t *testing.T) {
	rootDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}

	// Build a sample directory tree:
	//   videos/big.mp4          (5000 bytes)
	//   videos/sub/clip.mkv     (2000 bytes)
	//   docs/readme.md          (500 bytes)
	//   root-archive.zip        (1500 bytes)
	//   .ps-upload-temp         (9999 bytes - must be ignored)
	writeBlob := func(rel string, n int) {
		t.Helper()
		full := filepath.Join(rootDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("MkdirAll %s: %v", rel, err)
		}
		if err := os.WriteFile(full, bytes.Repeat([]byte("x"), n), 0o644); err != nil {
			t.Fatalf("WriteFile %s: %v", rel, err)
		}
	}

	writeBlob("videos/big.mp4", 5000)
	writeBlob("videos/sub/clip.mkv", 2000)
	writeBlob("docs/readme.md", 500)
	writeBlob("root-archive.zip", 1500)
	writeBlob(".ps-upload-temp", 9999)

	jail := NewJail([]config.MountRoot{
		{ID: "data", Name: "Data", Path: rootDir},
	})
	h := NewHandler(jail, t.TempDir())
	router := h.Routes("private")

	// 1. Root-level usage with top=2
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage?root=data&top=2", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp UsageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal usage response: %v", err)
	}
	if resp.TotalBytes != 9000 {
		t.Fatalf("expected totalBytes=9000, got %d", resp.TotalBytes)
	}
	if resp.FileCount != 4 {
		t.Fatalf("expected fileCount=4, got %d", resp.FileCount)
	}
	if len(resp.Children) != 3 {
		t.Fatalf("expected 3 top-level children, got %d: %+v", len(resp.Children), resp.Children)
	}
	if resp.Children[0].Name != "videos" || resp.Children[0].Bytes != 7000 || !resp.Children[0].IsDir {
		t.Fatalf("unexpected largest child: %+v", resp.Children[0])
	}
	if resp.Children[1].Name != "root-archive.zip" || resp.Children[1].Bytes != 1500 || resp.Children[1].IsDir {
		t.Fatalf("unexpected second child: %+v", resp.Children[1])
	}
	if len(resp.LargestFiles) != 2 {
		t.Fatalf("expected top 2 largest files, got %d", len(resp.LargestFiles))
	}
	if resp.LargestFiles[0].RelPath != "videos/big.mp4" || resp.LargestFiles[0].Bytes != 5000 {
		t.Fatalf("unexpected #1 largest file: %+v", resp.LargestFiles[0])
	}
	if resp.LargestFiles[1].RelPath != "videos/sub/clip.mkv" || resp.LargestFiles[1].ParentRel != "videos/sub" {
		t.Fatalf("unexpected #2 largest file: %+v", resp.LargestFiles[1])
	}

	// 2. Drill-down into subfolder "videos"
	subRec := httptest.NewRecorder()
	router.ServeHTTP(subRec, httptest.NewRequest(http.MethodGet, "/usage?root=data&path=videos", nil))
	if subRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for subfolder, got %d: %s", subRec.Code, subRec.Body.String())
	}
	var subResp UsageResponse
	_ = json.Unmarshal(subRec.Body.Bytes(), &subResp)
	if subResp.TotalBytes != 7000 || subResp.RelPath != "videos" || len(subResp.Children) != 2 {
		t.Fatalf("unexpected subfolder usage: %+v", subResp)
	}

	// 3. Reject non-directory target and path traversal
	fileRec := httptest.NewRecorder()
	router.ServeHTTP(fileRec, httptest.NewRequest(http.MethodGet, "/usage?root=data&path=root-archive.zip", nil))
	if fileRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for regular file, got %d", fileRec.Code)
	}
	travRec := httptest.NewRecorder()
	router.ServeHTTP(travRec, httptest.NewRequest(http.MethodGet, "/usage?root=data&path=../", nil))
	if travRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for path traversal, got %d", travRec.Code)
	}
}
