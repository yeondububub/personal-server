package mounts

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"personal-server/internal/config"
	"personal-server/internal/db"
	"personal-server/internal/files"
)

func setupMountsTest(t *testing.T, seed []config.MountRoot) (*Service, *files.Jail, http.Handler) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "mounts.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	jail := files.NewJail(nil)
	svc, err := NewService(conn, jail, seed)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	return svc, jail, svc.Routes()
}

func TestValidateHostDirSecurity(t *testing.T) {
	tmpDir := t.TempDir()
	realTmpDir, err := filepath.EvalSymlinks(tmpDir)
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}

	regularFile := filepath.Join(tmpDir, "file.txt")
	if err := os.WriteFile(regularFile, []byte("hello"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	validDir := filepath.Join(tmpDir, "data")
	if err := os.MkdirAll(validDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	symlinkToValid := filepath.Join(tmpDir, "data-link")
	if err := os.Symlink(validDir, symlinkToValid); err != nil {
		t.Fatalf("Symlink valid: %v", err)
	}

	symlinkToDev := filepath.Join(tmpDir, "dev-link")
	if err := os.Symlink("/dev", symlinkToDev); err != nil {
		t.Fatalf("Symlink /dev: %v", err)
	}

	cases := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "empty path", path: "   ", wantErr: true},
		{name: "missing path", path: filepath.Join(tmpDir, "does-not-exist"), wantErr: true},
		{name: "regular file", path: regularFile, wantErr: true},
		{name: "virtual fs /dev", path: "/dev", wantErr: true},
		{name: "symlink to /dev", path: symlinkToDev, wantErr: true},
		{name: "valid directory", path: validDir, wantErr: false},
		{name: "symlink to valid directory", path: symlinkToValid, wantErr: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := validateHostDir(tc.path)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got path %q", tc.path, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.path, err)
			}
			want := filepath.Join(realTmpDir, "data")
			if got != want {
				t.Fatalf("validateHostDir(%q) = %q, want %q", tc.path, got, want)
			}
		})
	}
}

func TestMountCRUDAndJailSync(t *testing.T) {
	base := t.TempDir()
	seedDir := filepath.Join(base, "seed-media")
	extraDir := filepath.Join(base, "extra-work")
	if err := os.MkdirAll(seedDir, 0o755); err != nil {
		t.Fatalf("MkdirAll seedDir: %v", err)
	}
	if err := os.MkdirAll(extraDir, 0o755); err != nil {
		t.Fatalf("MkdirAll extraDir: %v", err)
	}

	svc, jail, router := setupMountsTest(t, []config.MountRoot{
		{ID: "media", Name: "Media", Path: seedDir, ReadOnly: true, PrivateOnly: false},
	})

	// Seeded mount should be active in jail.
	if len(jail.Roots()) != 1 || jail.Roots()[0].ID != "media" {
		t.Fatalf("expected seeded root 'media', got %+v", jail.Roots())
	}

	// Re-running seedIfEmpty must not overwrite or duplicate existing rows.
	if err := svc.seedIfEmpty([]config.MountRoot{{ID: "other", Name: "Other", Path: extraDir}}); err != nil {
		t.Fatalf("seedIfEmpty: %v", err)
	}
	if items, err := svc.ListAll(); err != nil || len(items) != 1 {
		t.Fatalf("expected 1 mount after duplicate seed, got %d (err=%v)", len(items), err)
	}

	// Reject creating mount pointing to /dev.
	badBody, _ := json.Marshal(map[string]any{"name": "Dev", "hostPath": "/dev"})
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(badBody)))
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for /dev mount, got %d: %s", badRec.Code, badRec.Body.String())
	}

	// Create a new private mount with duplicate preferred ID "media" -> must slugify/uniquify.
	createBody, _ := json.Marshal(map[string]any{
		"id":          "media",
		"name":        "Work Vault",
		"hostPath":    extraDir,
		"readOnly":    false,
		"privateOnly": true,
	})
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(createBody)))
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create, got %d: %s", createRec.Code, createRec.Body.String())
	}
	var createResp struct {
		Mount MountInfo `json:"mount"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("unmarshal createResp: %v", err)
	}
	createdID := createResp.Mount.ID
	if createdID == "" || createdID == "media" {
		t.Fatalf("expected unique mount id distinct from 'media', got %q", createdID)
	}

	// Private tier sees both mounts; public tier hides privateOnly mount.
	if got := len(jail.RootsForTier("private")); got != 2 {
		t.Fatalf("expected 2 private roots, got %d", got)
	}
	if got := len(jail.RootsForTier("public")); got != 1 {
		t.Fatalf("expected 1 public root, got %d", got)
	}

	// Update mount to public + readOnly and verify jail reflects the change.
	updateBody, _ := json.Marshal(map[string]any{
		"name":        "Work Public RO",
		"readOnly":    true,
		"privateOnly": false,
	})
	updateRec := httptest.NewRecorder()
	router.ServeHTTP(updateRec, httptest.NewRequest(http.MethodPut, "/"+createdID, bytes.NewReader(updateBody)))
	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d: %s", updateRec.Code, updateRec.Body.String())
	}
	if got := len(jail.RootsForTier("public")); got != 2 {
		t.Fatalf("expected 2 public roots after update, got %d", got)
	}
	if r, ok := jail.Root(createdID); !ok || !r.ReadOnly || r.Name != "Work Public RO" {
		t.Fatalf("jail root not updated: ok=%v root=%+v", ok, r)
	}

	// Updating non-existent mount returns 404.
	missingUpd := httptest.NewRecorder()
	router.ServeHTTP(missingUpd, httptest.NewRequest(http.MethodPut, "/no-such-id", bytes.NewReader(updateBody)))
	if missingUpd.Code != http.StatusNotFound {
		t.Fatalf("expected 404 updating missing mount, got %d", missingUpd.Code)
	}

	// Delete created mount and verify removal from jail.
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, httptest.NewRequest(http.MethodDelete, "/"+createdID, nil))
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d", delRec.Code)
	}
	if _, ok := jail.Root(createdID); ok {
		t.Fatalf("deleted mount %q still present in jail", createdID)
	}

	// Deleting again returns 404.
	delAgain := httptest.NewRecorder()
	router.ServeHTTP(delAgain, httptest.NewRequest(http.MethodDelete, "/"+createdID, nil))
	if delAgain.Code != http.StatusNotFound {
		t.Fatalf("expected 404 deleting already-removed mount, got %d", delAgain.Code)
	}
}

func TestBrowseHostFiltersHiddenAndFiles(t *testing.T) {
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "alpha"), 0o755); err != nil {
		t.Fatalf("MkdirAll alpha: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(base, ".secret-dir"), 0o755); err != nil {
		t.Fatalf("MkdirAll .secret-dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(base, "plain.txt"), []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile plain.txt: %v", err)
	}

	_, _, router := setupMountsTest(t, nil)

	// Default browse hides dotfiles and omits regular files.
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/browse-host?path="+base, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on browse-host, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Directories []struct {
			Name string `json:"name"`
		} `json:"directories"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal browse response: %v", err)
	}
	if len(resp.Directories) != 1 || resp.Directories[0].Name != "alpha" {
		t.Fatalf("expected only [alpha], got %+v", resp.Directories)
	}

	// hidden=1 includes hidden directories but still excludes regular files.
	recHidden := httptest.NewRecorder()
	router.ServeHTTP(recHidden, httptest.NewRequest(http.MethodGet, "/browse-host?path="+base+"&hidden=1", nil))
	if recHidden.Code != http.StatusOK {
		t.Fatalf("expected 200 on browse-host hidden=1, got %d", recHidden.Code)
	}
	var respHidden struct {
		Directories []struct {
			Name string `json:"name"`
		} `json:"directories"`
	}
	if err := json.Unmarshal(recHidden.Body.Bytes(), &respHidden); err != nil {
		t.Fatalf("unmarshal browse hidden response: %v", err)
	}
	if len(respHidden.Directories) != 2 {
		t.Fatalf("expected 2 dirs with hidden=1, got %+v", respHidden.Directories)
	}
}
