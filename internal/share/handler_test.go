package share

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"personal-server/internal/config"
	"personal-server/internal/db"
	"personal-server/internal/files"
)

type shareTestEnv struct {
	handler    *Handler
	jail       *files.Jail
	rootDir    string
	privateDir string
	roDir      string
	adminPriv  http.Handler
	adminPub   http.Handler
	pubShare   http.Handler
	pubReq     http.Handler
}

func setupShareTest(t *testing.T) *shareTestEnv {
	t.Helper()
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	conn, err := db.Open(filepath.Join(tmp, "share.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	rootDir := filepath.Join(tmp, "public-mount")
	privateDir := filepath.Join(tmp, "private-mount")
	roDir := filepath.Join(tmp, "ro-mount")
	for _, dir := range []string{rootDir, privateDir, roDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("MkdirAll %s: %v", dir, err)
		}
	}

	jail := files.NewJail([]config.MountRoot{
		{ID: "pub", Name: "Public", Path: rootDir, ReadOnly: false, PrivateOnly: false},
		{ID: "priv", Name: "Private", Path: privateDir, ReadOnly: false, PrivateOnly: true},
		{ID: "ro", Name: "ReadOnly", Path: roDir, ReadOnly: true, PrivateOnly: false},
	})

	h, err := NewHandler(conn, jail, "https://example.test", false)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}

	return &shareTestEnv{
		handler:    h,
		jail:       jail,
		rootDir:    rootDir,
		privateDir: privateDir,
		roDir:      roDir,
		adminPriv:  h.AdminRoutesForTier("private"),
		adminPub:   h.AdminRoutesForTier("public"),
		pubShare:   h.PublicRoutes(),
		pubReq:     h.PublicRequestRoutes(),
	}
}

func TestHMACKeyPersistenceAcrossRestarts(t *testing.T) {
	tmp := t.TempDir()
	conn, err := db.Open(filepath.Join(tmp, "hmac.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer func() { _ = conn.Close() }()

	jail := files.NewJail(nil)
	h1, err := NewHandler(conn, jail, "", false)
	if err != nil {
		t.Fatalf("NewHandler #1: %v", err)
	}
	h2, err := NewHandler(conn, jail, "", false)
	if err != nil {
		t.Fatalf("NewHandler #2: %v", err)
	}

	sig1 := h1.signShareUnlock("tok-abc", 1800000000)
	sig2 := h2.signShareUnlock("tok-abc", 1800000000)
	if sig1 != sig2 {
		t.Fatalf("expected persisted HMAC key to produce identical signature across restarts")
	}
}

func TestShareLinkLifecycleAndPasswordRateLimit(t *testing.T) {
	env := setupShareTest(t)

	filePath := filepath.Join(env.rootDir, "notes.txt")
	if err := os.WriteFile(filePath, []byte("secret document content"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Create password-protected share link with allowDownload=true.
	createBody, _ := json.Marshal(map[string]any{
		"rootId":        "pub",
		"relPath":       "notes.txt",
		"password":      "s3cr3t!",
		"expiresHours":  24,
		"allowDownload": true,
	})
	rec := httptest.NewRecorder()
	env.adminPriv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(createBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create share failed: %d %s", rec.Code, rec.Body.String())
	}
	var createResp struct {
		Share ShareItem `json:"share"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("unmarshal createResp: %v", err)
	}
	token := createResp.Share.Token
	if token == "" || !createResp.Share.HasPassword {
		t.Fatalf("unexpected share item: %+v", createResp.Share)
	}

	// Locked info must not leak filename or size.
	infoRec := httptest.NewRecorder()
	env.pubShare.ServeHTTP(infoRec, httptest.NewRequest(http.MethodGet, "/"+token, nil))
	if infoRec.Code != http.StatusOK {
		t.Fatalf("locked info status=%d", infoRec.Code)
	}
	var lockedInfo map[string]any
	_ = json.Unmarshal(infoRec.Body.Bytes(), &lockedInfo)
	if lockedInfo["locked"] != true || lockedInfo["requiresPassword"] != true {
		t.Fatalf("expected locked=true, got %+v", lockedInfo)
	}
	if _, leaked := lockedInfo["name"]; leaked {
		t.Fatalf("locked share leaked file name: %+v", lockedInfo)
	}

	// Unauthenticated download/stream must be rejected (403).
	for _, ep := range []string{"/" + token + "/download", "/" + token + "/stream"} {
		r := httptest.NewRecorder()
		env.pubShare.ServeHTTP(r, httptest.NewRequest(http.MethodGet, ep, nil))
		if r.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for locked %s, got %d", ep, r.Code)
		}
	}

	// Forged unlock cookie must be rejected (403).
	forgedReq := httptest.NewRequest(http.MethodGet, "/"+token+"/download", nil)
	forgedReq.AddCookie(&http.Cookie{Name: shareCookieName(token), Value: "deadbeef"})
	forgedRec := httptest.NewRecorder()
	env.pubShare.ServeHTTP(forgedRec, forgedReq)
	if forgedRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for forged cookie, got %d", forgedRec.Code)
	}

	// 5 wrong password attempts -> 401; 6th attempt -> 429 Too Many Requests with Retry-After.
	for i := 1; i <= 6; i++ {
		badPw, _ := json.Marshal(map[string]string{"password": "wrong"})
		req := httptest.NewRequest(http.MethodPost, "/"+token+"/unlock", bytes.NewReader(badPw))
		req.RemoteAddr = "198.51.100.10:12345"
		r := httptest.NewRecorder()
		env.pubShare.ServeHTTP(r, req)
		if i <= 5 && r.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected 401, got %d", i, r.Code)
		}
		if i == 6 {
			if r.Code != http.StatusTooManyRequests {
				t.Fatalf("attempt 6: expected 429, got %d: %s", r.Code, r.Body.String())
			}
			if r.Header().Get("Retry-After") == "" {
				t.Fatalf("expected Retry-After header on 429")
			}
		}
	}

	// Correct password from another IP succeeds and issues HttpOnly cookie.
	okPw, _ := json.Marshal(map[string]string{"password": "s3cr3t!"})
	unlockReq := httptest.NewRequest(http.MethodPost, "/"+token+"/unlock", bytes.NewReader(okPw))
	unlockReq.RemoteAddr = "198.51.100.20:54321"
	unlockRec := httptest.NewRecorder()
	env.pubShare.ServeHTTP(unlockRec, unlockReq)
	if unlockRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid unlock, got %d: %s", unlockRec.Code, unlockRec.Body.String())
	}
	cookies := unlockRec.Result().Cookies()
	if len(cookies) == 0 || cookies[0].Name != shareCookieName(token) || !cookies[0].HttpOnly {
		t.Fatalf("expected HttpOnly share unlock cookie, got %+v", cookies)
	}
	unlockCookie := cookies[0]

	// With valid cookie, download succeeds and returns file body.
	dlReq := httptest.NewRequest(http.MethodGet, "/"+token+"/download", nil)
	dlReq.AddCookie(unlockCookie)
	dlRec := httptest.NewRecorder()
	env.pubShare.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusOK || dlRec.Body.String() != "secret document content" {
		t.Fatalf("expected 200 with file content, got %d %q", dlRec.Code, dlRec.Body.String())
	}

	// Disabling allowDownload blocks /download even when unlocked.
	_, err := env.handler.db.Exec(`UPDATE share_links SET allow_download = 0 WHERE token = ?`, token)
	if err != nil {
		t.Fatalf("update allow_download: %v", err)
	}
	noDlReq := httptest.NewRequest(http.MethodGet, "/"+token+"/download", nil)
	noDlReq.AddCookie(unlockCookie)
	noDlRec := httptest.NewRecorder()
	env.pubShare.ServeHTTP(noDlRec, noDlReq)
	if noDlRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when allow_download=0, got %d", noDlRec.Code)
	}

	// Expired share link returns 404 and is purged by CleanupExpired.
	_, err = env.handler.db.Exec(`UPDATE share_links SET expires_at = ? WHERE token = ?`, time.Now().Add(-time.Minute).Unix(), token)
	if err != nil {
		t.Fatalf("expire share: %v", err)
	}
	expRec := httptest.NewRecorder()
	env.pubShare.ServeHTTP(expRec, httptest.NewRequest(http.MethodGet, "/"+token, nil))
	if expRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for expired share, got %d", expRec.Code)
	}
	env.handler.CleanupExpired()
	var remaining int
	_ = env.handler.db.QueryRow(`SELECT COUNT(*) FROM share_links WHERE token = ?`, token).Scan(&remaining)
	if remaining != 0 {
		t.Fatalf("expected CleanupExpired to delete expired share, remaining=%d", remaining)
	}
}

func TestShareFolderBrowsingTraversalAndSymlinkEscape(t *testing.T) {
	env := setupShareTest(t)

	// Layout:
	//   pub/secret.txt                      (outside shared folder)
	//   pub/shared/nested/hello.txt         (inside shared folder)
	//   pub/shared/.env                     (hidden file)
	//   pub/shared/#recycle/deleted.txt     (recycle bin)
	//   pub/shared/escape_link -> ../secret.txt (symlink escape)
	if err := os.WriteFile(filepath.Join(env.rootDir, "secret.txt"), []byte("TOP SECRET"), 0o600); err != nil {
		t.Fatalf("WriteFile secret: %v", err)
	}
	sharedDir := filepath.Join(env.rootDir, "shared")
	if err := os.MkdirAll(filepath.Join(sharedDir, "nested"), 0o755); err != nil {
		t.Fatalf("MkdirAll nested: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(sharedDir, "#recycle"), 0o755); err != nil {
		t.Fatalf("MkdirAll #recycle: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sharedDir, "nested", "hello.txt"), []byte("hello world"), 0o644); err != nil {
		t.Fatalf("WriteFile hello: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sharedDir, ".env"), []byte("TOKEN=123"), 0o600); err != nil {
		t.Fatalf("WriteFile .env: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sharedDir, "#recycle", "deleted.txt"), []byte("trash"), 0o600); err != nil {
		t.Fatalf("WriteFile trash: %v", err)
	}
	if err := os.Symlink(filepath.Join(env.rootDir, "secret.txt"), filepath.Join(sharedDir, "escape_link")); err != nil {
		t.Fatalf("Symlink escape_link: %v", err)
	}

	createBody, _ := json.Marshal(map[string]any{
		"rootId":        "pub",
		"relPath":       "shared",
		"expiresHours":  24,
		"allowDownload": true,
	})
	rec := httptest.NewRecorder()
	env.adminPriv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(createBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create folder share failed: %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Share ShareItem `json:"share"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	token := resp.Share.Token

	// Listing root of shared folder must only include "nested" (no .env, no #recycle, no escape_link).
	listRec := httptest.NewRecorder()
	env.pubShare.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/"+token+"/list", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list failed: %d %s", listRec.Code, listRec.Body.String())
	}
	var listResp struct {
		Entries []files.Entry `json:"entries"`
	}
	_ = json.Unmarshal(listRec.Body.Bytes(), &listResp)
	if len(listResp.Entries) != 1 || listResp.Entries[0].Name != "nested" {
		t.Fatalf("expected only [nested], got %+v", listResp.Entries)
	}

	// Legitimate nested file stream succeeds.
	okRec := httptest.NewRecorder()
	env.pubShare.ServeHTTP(okRec, httptest.NewRequest(http.MethodGet, "/"+token+"/stream?path=nested/hello.txt", nil))
	if okRec.Code != http.StatusOK || okRec.Body.String() != "hello world" {
		t.Fatalf("expected 200 hello world, got %d %q", okRec.Code, okRec.Body.String())
	}

	// Path traversal, #recycle access, and symlink escape must all be blocked.
	attacks := []string{
		"/" + token + "/list?path=..",
		"/" + token + "/list?path=../",
		"/" + token + "/list?path=%23recycle",
		"/" + token + "/stream?path=../secret.txt",
		"/" + token + "/download?path=../secret.txt",
		"/" + token + "/stream?path=escape_link",
		"/" + token + "/download?path=escape_link",
		"/" + token + "/stream?path=%23recycle/deleted.txt",
	}
	for _, target := range attacks {
		r := httptest.NewRecorder()
		env.pubShare.ServeHTTP(r, httptest.NewRequest(http.MethodGet, target, nil))
		if r.Code == http.StatusOK {
			t.Fatalf("security bypass! %s returned 200 with body %q", target, r.Body.String())
		}
	}
}

func TestSharePermissionAndPrivateTierIsolation(t *testing.T) {
	env := setupShareTest(t)
	if err := os.WriteFile(filepath.Join(env.privateDir, "priv.txt"), []byte("private"), 0o600); err != nil {
		t.Fatalf("WriteFile priv: %v", err)
	}

	// Public tier cannot create a share on a PrivateOnly mount.
	body, _ := json.Marshal(map[string]any{
		"rootId":        "priv",
		"relPath":       "priv.txt",
		"expiresHours":  24,
		"allowDownload": true,
	})
	pubCreate := httptest.NewRecorder()
	env.adminPub.ServeHTTP(pubCreate, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
	if pubCreate.Code != http.StatusForbidden {
		t.Fatalf("expected 403 creating private mount share from public tier, got %d", pubCreate.Code)
	}

	// Private tier can create it, but public tier list/delete must not see or delete it.
	privCreate := httptest.NewRecorder()
	env.adminPriv.ServeHTTP(privCreate, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
	if privCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 from private tier, got %d", privCreate.Code)
	}
	var created struct {
		Share ShareItem `json:"share"`
	}
	_ = json.Unmarshal(privCreate.Body.Bytes(), &created)

	pubList := httptest.NewRecorder()
	env.adminPub.ServeHTTP(pubList, httptest.NewRequest(http.MethodGet, "/", nil))
	var listResp struct {
		Shares []ShareItem `json:"shares"`
	}
	_ = json.Unmarshal(pubList.Body.Bytes(), &listResp)
	if len(listResp.Shares) != 0 {
		t.Fatalf("public tier should not see private mount shares, got %+v", listResp.Shares)
	}

	pubDel := httptest.NewRecorder()
	env.adminPub.ServeHTTP(pubDel, httptest.NewRequest(http.MethodDelete, "/"+created.Share.Token, nil))
	if pubDel.Code != http.StatusForbidden {
		t.Fatalf("expected 403 deleting private mount share from public tier, got %d", pubDel.Code)
	}

	// Permission checker denial blocks admin create/delete even on private tier.
	env.handler.SetPermissionChecker(func(_ *http.Request, _ string) (bool, bool) {
		return false, false
	})
	deniedDel := httptest.NewRecorder()
	env.adminPriv.ServeHTTP(deniedDel, httptest.NewRequest(http.MethodDelete, "/"+created.Share.Token, nil))
	if deniedDel.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when permChecker denies read, got %d", deniedDel.Code)
	}
}

func buildMultipartUpload(t *testing.T, filesMap map[string][]byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for name, data := range filesMap {
		fw, err := mw.CreateFormFile("files", name)
		if err != nil {
			t.Fatalf("CreateFormFile: %v", err)
		}
		if _, err := io.Copy(fw, bytes.NewReader(data)); err != nil {
			t.Fatalf("Copy: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("mw.Close: %v", err)
	}
	return &buf, mw.FormDataContentType()
}

func TestFileRequestUploadSecurityAndLimits(t *testing.T) {
	env := setupShareTest(t)

	dropDir := filepath.Join(env.rootDir, "inbox")
	if err := os.MkdirAll(dropDir, 0o755); err != nil {
		t.Fatalf("MkdirAll inbox: %v", err)
	}
	regularFile := filepath.Join(env.rootDir, "not-a-dir.txt")
	if err := os.WriteFile(regularFile, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Read-only mount cannot create a file request (403).
	roBody, _ := json.Marshal(map[string]any{"rootId": "ro", "relPath": "", "title": "RO"})
	roRec := httptest.NewRecorder()
	env.adminPriv.ServeHTTP(roRec, httptest.NewRequest(http.MethodPost, "/requests", bytes.NewReader(roBody)))
	if roRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on read-only mount request, got %d", roRec.Code)
	}

	// Non-directory target cannot create a file request (400).
	fileBody, _ := json.Marshal(map[string]any{"rootId": "pub", "relPath": "not-a-dir.txt"})
	fileRec := httptest.NewRecorder()
	env.adminPriv.ServeHTTP(fileRec, httptest.NewRequest(http.MethodPost, "/requests", bytes.NewReader(fileBody)))
	if fileRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on non-directory file request, got %d", fileRec.Code)
	}

	// Create password-protected file request with 1 MB per-file limit.
	reqBody, _ := json.Marshal(map[string]any{
		"rootId":       "pub",
		"relPath":      "inbox",
		"title":        "Drop Box",
		"password":     "upload-pw",
		"expiresHours": 24,
		"maxMB":        1,
	})
	createRec := httptest.NewRecorder()
	env.adminPriv.ServeHTTP(createRec, httptest.NewRequest(http.MethodPost, "/requests", bytes.NewReader(reqBody)))
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create request failed: %d %s", createRec.Code, createRec.Body.String())
	}
	var createResp struct {
		Request FileRequestItem `json:"request"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &createResp)
	token := createResp.Request.Token

	// Unauthenticated upload is blocked (403).
	mpBuf, ct := buildMultipartUpload(t, map[string][]byte{"report.txt": []byte("v1")})
	unauthReq := httptest.NewRequest(http.MethodPost, "/"+token+"/upload", mpBuf)
	unauthReq.Header.Set("Content-Type", ct)
	unauthRec := httptest.NewRecorder()
	env.pubReq.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for locked file request upload, got %d", unauthRec.Code)
	}

	// Unlock with valid password.
	okPw, _ := json.Marshal(map[string]string{"password": "upload-pw"})
	unlockReq := httptest.NewRequest(http.MethodPost, "/"+token+"/unlock", bytes.NewReader(okPw))
	unlockReq.RemoteAddr = "198.51.100.30:1111"
	unlockRec := httptest.NewRecorder()
	env.pubReq.ServeHTTP(unlockRec, unlockReq)
	if unlockRec.Code != http.StatusOK {
		t.Fatalf("unlock request failed: %d %s", unlockRec.Code, unlockRec.Body.String())
	}
	reqCookie := unlockRec.Result().Cookies()[0]

	// Upload valid file + dotfile (dotfile must be ignored, valid file saved).
	mpBuf1, ct1 := buildMultipartUpload(t, map[string][]byte{
		"report.txt": []byte("first version"),
		".bashrc":    []byte("evil"),
	})
	up1 := httptest.NewRequest(http.MethodPost, "/"+token+"/upload", mpBuf1)
	up1.Header.Set("Content-Type", ct1)
	up1.AddCookie(reqCookie)
	up1Rec := httptest.NewRecorder()
	env.pubReq.ServeHTTP(up1Rec, up1)
	if up1Rec.Code != http.StatusCreated {
		t.Fatalf("upload #1 failed: %d %s", up1Rec.Code, up1Rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dropDir, ".bashrc")); !os.IsNotExist(err) {
		t.Fatalf("dotfile .bashrc should not have been saved")
	}

	// Uploading same filename again must not overwrite; must create "report (2).txt".
	mpBuf2, ct2 := buildMultipartUpload(t, map[string][]byte{
		"report.txt": []byte("second version"),
	})
	up2 := httptest.NewRequest(http.MethodPost, "/"+token+"/upload", mpBuf2)
	up2.Header.Set("Content-Type", ct2)
	up2.AddCookie(reqCookie)
	up2Rec := httptest.NewRecorder()
	env.pubReq.ServeHTTP(up2Rec, up2)
	if up2Rec.Code != http.StatusCreated {
		t.Fatalf("upload #2 failed: %d %s", up2Rec.Code, up2Rec.Body.String())
	}
	raw1, _ := os.ReadFile(filepath.Join(dropDir, "report.txt"))
	raw2, _ := os.ReadFile(filepath.Join(dropDir, "report (2).txt"))
	if string(raw1) != "first version" || string(raw2) != "second version" {
		t.Fatalf("unexpected saved contents: v1=%q v2=%q", string(raw1), string(raw2))
	}

	// Oversized file (> 1 MB) returns 413 and leaves no .ps-upload-* temp file behind.
	oversized := bytes.Repeat([]byte("A"), 1*1024*1024+128)
	mpBig, ctBig := buildMultipartUpload(t, map[string][]byte{"huge.bin": oversized})
	upBig := httptest.NewRequest(http.MethodPost, "/"+token+"/upload", mpBig)
	upBig.Header.Set("Content-Type", ctBig)
	upBig.AddCookie(reqCookie)
	upBigRec := httptest.NewRecorder()
	env.pubReq.ServeHTTP(upBigRec, upBig)
	if upBigRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for oversized file, got %d: %s", upBigRec.Code, upBigRec.Body.String())
	}
	entries, _ := os.ReadDir(dropDir)
	for _, de := range entries {
		if strings.HasPrefix(de.Name(), ".ps-upload-") || de.Name() == "huge.bin" {
			t.Fatalf("leftover temp or oversized file found: %s", de.Name())
		}
	}

	// Expired file request returns 404.
	_, _ = env.handler.db.Exec(`UPDATE file_requests SET expires_at = ? WHERE token = ?`, time.Now().Add(-time.Minute).Unix(), token)
	expRec := httptest.NewRecorder()
	env.pubReq.ServeHTTP(expRec, httptest.NewRequest(http.MethodGet, "/"+token, nil))
	if expRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for expired file request, got %d", expRec.Code)
	}
}
