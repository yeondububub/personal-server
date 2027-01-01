package files

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"personal-server/internal/config"
)

func TestHandleDuplicatesFindsExactMatchesAndSkipsRecycle(t *testing.T) {
	rootDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}

	writeFile := func(rel string, data []byte, mod time.Time) {
		t.Helper()
		full := filepath.Join(rootDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("MkdirAll %s: %v", rel, err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatalf("WriteFile %s: %v", rel, err)
		}
		if err := os.Chtimes(full, mod, mod); err != nil {
			t.Fatalf("Chtimes %s: %v", rel, err)
		}
	}

	tOld := time.Unix(1700000000, 0)
	tNew := time.Unix(1700003600, 0)

	// Duplicate group A (2048 bytes, 2 copies + 1 copy in #recycle that must be ignored)
	payloadA := bytes.Repeat([]byte("A"), 2048)
	writeFile("docs/orig.txt", payloadA, tOld)
	writeFile("backup/copy.txt", payloadA, tNew)
	writeFile("#recycle/deleted_copy.txt", payloadA, tNew)

	// Same size as payloadA (2048 bytes), different content -> must NOT match
	payloadB := bytes.Repeat([]byte("B"), 2048)
	writeFile("docs/different.txt", payloadB, tOld)

	// Small duplicate (500 bytes) -> filtered out when minSizeKB=1
	small := bytes.Repeat([]byte("S"), 500)
	writeFile("tiny1.txt", small, tOld)
	writeFile("tiny2.txt", small, tNew)

	// Larger duplicate (> 128 KB to exercise partial head+tail hash + full hash)
	bigHead := bytes.Repeat([]byte("H"), 70*1024)
	bigMid1 := bytes.Repeat([]byte("1"), 20*1024)
	bigMid2 := bytes.Repeat([]byte("2"), 20*1024)
	bigTail := bytes.Repeat([]byte("T"), 70*1024)
	bigFile1 := append(append(append([]byte{}, bigHead...), bigMid1...), bigTail...)
	bigFile2 := append(append(append([]byte{}, bigHead...), bigMid2...), bigTail...)

	writeFile("media/movie.mp4", bigFile1, tOld)
	writeFile("media/copy/movie_dup.mp4", bigFile1, tNew)
	// Same head + tail + size as bigFile1, different middle -> must NOT be grouped with bigFile1!
	writeFile("media/same_edges_diff_mid.mp4", bigFile2, tNew)

	jail := NewJail([]config.MountRoot{
		{ID: "data", Name: "Data", Path: rootDir},
	})
	h := NewHandler(jail, t.TempDir())
	router := h.Routes("private")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/duplicates?root=data&minSizeKB=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp DuplicatesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal duplicates response: %v", err)
	}

	if resp.TotalGroups != 2 {
		t.Fatalf("expected 2 duplicate groups, got %d: %+v", resp.TotalGroups, resp.Groups)
	}
	if resp.DuplicateFiles != 2 {
		t.Fatalf("expected 2 removable duplicate files, got %d", resp.DuplicateFiles)
	}

	// Largest wastedBytes group (media/movie.mp4) should come first, oldest file first inside group.
	g0 := resp.Groups[0]
	if g0.Count != 2 || g0.Files[0].RelPath != "media/movie.mp4" || g0.Files[1].RelPath != "media/copy/movie_dup.mp4" {
		t.Fatalf("unexpected first group: %+v", g0)
	}
	g1 := resp.Groups[1]
	if g1.Count != 2 || g1.Files[0].RelPath != "docs/orig.txt" || g1.Files[1].RelPath != "backup/copy.txt" {
		t.Fatalf("unexpected second group: %+v", g1)
	}

	// With minSizeKB=0, tiny1.txt + tiny2.txt should also appear (3 groups total).
	recAll := httptest.NewRecorder()
	router.ServeHTTP(recAll, httptest.NewRequest(http.MethodGet, "/duplicates?root=data&minSizeKB=0", nil))
	if recAll.Code != http.StatusOK {
		t.Fatalf("expected 200 for minSizeKB=0, got %d", recAll.Code)
	}
	var respAll DuplicatesResponse
	_ = json.Unmarshal(recAll.Body.Bytes(), &respAll)
	if respAll.TotalGroups != 3 {
		t.Fatalf("expected 3 groups with minSizeKB=0, got %d", respAll.TotalGroups)
	}

	// Path traversal blocked
	travRec := httptest.NewRecorder()
	router.ServeHTTP(travRec, httptest.NewRequest(http.MethodGet, "/duplicates?root=data&path=../", nil))
	if travRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for traversal, got %d", travRec.Code)
	}
}
