package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"personal-server/internal/config"
	"personal-server/internal/db"
)

func TestUserManagementAndMountPermissions(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = conn.Close() }()

	cfg := config.Config{}
	cfg.Auth.InitialAdminUsername = "admin"
	cfg.Auth.InitialAdminPassword = "admin-password-123"
	cfg.Auth.SessionTTLHours = 24

	svc, err := NewService(conn, cfg)
	if err != nil {
		t.Fatalf("new auth service: %v", err)
	}

	// Login as admin to get session cookie.
	loginBody := `{"username":"admin","password":"admin-password-123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(loginBody))
	rec := httptest.NewRecorder()
	svc.HandleLogin("private").ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", rec.Code, rec.Body.String())
	}
	adminCookies := rec.Result().Cookies()

	router := svc.RequireAuth(svc.AdminUserRoutes())

	// Create regular user with mount permissions.
	createPayload := `{"username":"alice","password":"alice-password-123","role":"user","permissions":{"media":"ro","shared":"rw"}}`
	cReq := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(createPayload))
	for _, c := range adminCookies {
		cReq.AddCookie(c)
	}
	cRec := httptest.NewRecorder()
	router.ServeHTTP(cRec, cReq)
	if cRec.Code != http.StatusCreated {
		t.Fatalf("create user failed: %d %s", cRec.Code, cRec.Body.String())
	}

	var createResp struct {
		User ManagedUser `json:"user"`
	}
	if err := json.Unmarshal(cRec.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("decode create resp: %v", err)
	}
	aliceID := createResp.User.ID

	// Verify CheckMountPermission for alice and admin.
	if r, w := svc.CheckMountPermission(aliceID, "user", "media"); !r || w {
		t.Fatalf("expected media=ro for alice, got r=%v w=%v", r, w)
	}
	if r, w := svc.CheckMountPermission(aliceID, "user", "shared"); !r || !w {
		t.Fatalf("expected shared=rw for alice, got r=%v w=%v", r, w)
	}
	if r, w := svc.CheckMountPermission(aliceID, "user", "secret"); r || w {
		t.Fatalf("expected secret=none for alice, got r=%v w=%v", r, w)
	}
	if r, w := svc.CheckMountPermission(1, "admin", "secret"); !r || !w {
		t.Fatalf("expected admin to always have rw, got r=%v w=%v", r, w)
	}

	// Login as alice and verify RequireAdmin blocks access to /users.
	aliceLoginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"username":"alice","password":"alice-password-123"}`))
	aliceLoginRec := httptest.NewRecorder()
	svc.HandleLogin("private").ServeHTTP(aliceLoginRec, aliceLoginReq)
	if aliceLoginRec.Code != http.StatusOK {
		t.Fatalf("alice login failed: %d", aliceLoginRec.Code)
	}
	aliceCookies := aliceLoginRec.Result().Cookies()

	listReq := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range aliceCookies {
		listReq.AddCookie(c)
	}
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin on /users, got %d", listRec.Code)
	}

	// Admin cannot delete self.
	selfDelReq := httptest.NewRequest(http.MethodDelete, "/1", nil)
	for _, c := range adminCookies {
		selfDelReq.AddCookie(c)
	}
	selfDelRec := httptest.NewRecorder()
	router.ServeHTTP(selfDelRec, selfDelReq)
	if selfDelRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when deleting self, got %d", selfDelRec.Code)
	}
}
