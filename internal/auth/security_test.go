package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"personal-server/internal/config"
	"personal-server/internal/db"
)

func TestTOTPGenerateAndValidate(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret: %v", err)
	}
	now := time.Unix(1700000000, 0)
	code, err := GenerateTOTPCode(secret, now)
	if err != nil {
		t.Fatalf("GenerateTOTPCode: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("expected 6-digit code, got %q", code)
	}
	if !ValidateTOTPCode(secret, code, now) {
		t.Fatalf("expected current code to validate")
	}
	if !ValidateTOTPCode(secret, code, now.Add(25*time.Second)) {
		t.Fatalf("expected code within skew window to validate")
	}
	if ValidateTOTPCode(secret, "000000", now) && code != "000000" {
		t.Fatalf("expected wrong code to fail")
	}

	uri := BuildOTPAuthURI("Personal Server", "admin", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected otpauth uri: %q", uri)
	}
	svg, err := GenerateQRSVG(uri)
	if err != nil {
		t.Fatalf("GenerateQRSVG: %v", err)
	}
	if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, "<path d=") {
		t.Fatalf("unexpected qr svg: %q", svg)
	}
}

func TestSessionsLoginHistoryAndTOTPFlow(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer func() { _ = conn.Close() }()

	cfg := config.Default()
	cfg.Auth.InitialAdminUsername = "admin"
	cfg.Auth.InitialAdminPassword = "password1234"
	svc, err := NewService(conn, cfg)
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	r := chi.NewRouter()
	r.Post("/api/auth/login", svc.HandleLogin("private"))
	r.Group(func(authed chi.Router) {
		authed.Use(svc.RequireAuth)
		authed.Get("/api/auth/sessions", svc.HandleListSessions)
		authed.Delete("/api/auth/sessions", svc.HandleRevokeOtherSessions)
		authed.Delete("/api/auth/sessions/{id}", svc.HandleRevokeSession)
		authed.Get("/api/auth/login-history", svc.HandleLoginHistory)
		authed.Get("/api/auth/totp", svc.HandleTOTPStatus)
		authed.Post("/api/auth/totp/setup", svc.HandleTOTPSetup)
		authed.Post("/api/auth/totp/enable", svc.HandleTOTPEnable)
		authed.Post("/api/auth/totp/disable", svc.HandleTOTPDisable)
	})

	doLogin := func(pw, totp, ua, ip string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{
			"username": "admin",
			"password": pw,
			"totpCode": totp,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
		req.Header.Set("User-Agent", ua)
		req.RemoteAddr = ip + ":12345"
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 1. Failed login recorded in history
	failRec := doLogin("wrongpass", "", "Mozilla/5.0 Chrome/120.0", "10.0.0.5")
	if failRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", failRec.Code)
	}

	// 2. Two successful sessions
	rec1 := doLogin("password1234", "", "Mozilla/5.0 (Macintosh; Intel Mac OS X) Chrome/120.0", "10.0.0.10")
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200 for login 1, got %d: %s", rec1.Code, rec1.Body.String())
	}
	cookie1 := rec1.Result().Cookies()[0]

	rec2 := doLogin("password1234", "", "Mozilla/5.0 (iPhone) Safari/605.1", "10.0.0.20")
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for login 2, got %d", rec2.Code)
	}
	cookie2 := rec2.Result().Cookies()[0]

	// 3. List sessions from cookie1
	sessReq := httptest.NewRequest(http.MethodGet, "/api/auth/sessions", nil)
	sessReq.AddCookie(cookie1)
	sessRec := httptest.NewRecorder()
	r.ServeHTTP(sessRec, sessReq)
	if sessRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for sessions, got %d", sessRec.Code)
	}
	var sessResp struct {
		Sessions []SessionInfo `json:"sessions"`
	}
	if err := json.Unmarshal(sessRec.Body.Bytes(), &sessResp); err != nil {
		t.Fatalf("unmarshal sessions: %v", err)
	}
	if len(sessResp.Sessions) != 2 {
		t.Fatalf("expected 2 active sessions, got %d", len(sessResp.Sessions))
	}

	// 4. Revoke other sessions from cookie1 -> cookie2 must fail auth
	revReq := httptest.NewRequest(http.MethodDelete, "/api/auth/sessions", nil)
	revReq.AddCookie(cookie1)
	revRec := httptest.NewRecorder()
	r.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusOK {
		t.Fatalf("expected 200 revoking others, got %d", revRec.Code)
	}

	check2Req := httptest.NewRequest(http.MethodGet, "/api/auth/sessions", nil)
	check2Req.AddCookie(cookie2)
	check2Rec := httptest.NewRecorder()
	r.ServeHTTP(check2Rec, check2Req)
	if check2Rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected cookie2 to be unauthorized after revoke, got %d", check2Rec.Code)
	}

	// 5. Login history contains 1 failure + 2 successes
	histReq := httptest.NewRequest(http.MethodGet, "/api/auth/login-history", nil)
	histReq.AddCookie(cookie1)
	histRec := httptest.NewRecorder()
	r.ServeHTTP(histRec, histReq)
	var histResp struct {
		History []LoginHistoryEntry `json:"history"`
	}
	if err := json.Unmarshal(histRec.Body.Bytes(), &histResp); err != nil {
		t.Fatalf("unmarshal history: %v", err)
	}
	if len(histResp.History) != 3 {
		t.Fatalf("expected 3 history entries, got %d", len(histResp.History))
	}

	// 6. TOTP setup + enable + login challenge
	setupReq := httptest.NewRequest(http.MethodPost, "/api/auth/totp/setup", nil)
	setupReq.AddCookie(cookie1)
	setupRec := httptest.NewRecorder()
	r.ServeHTTP(setupRec, setupReq)
	if setupRec.Code != http.StatusOK {
		t.Fatalf("totp setup failed: %d %s", setupRec.Code, setupRec.Body.String())
	}
	var setupResp struct {
		Secret     string `json:"secret"`
		OTPAuthURI string `json:"otpauthUri"`
		QRSVG      string `json:"qrSvg"`
	}
	if err := json.Unmarshal(setupRec.Body.Bytes(), &setupResp); err != nil {
		t.Fatalf("unmarshal setup: %v", err)
	}
	if setupResp.Secret == "" || !strings.Contains(setupResp.QRSVG, "<svg") {
		t.Fatalf("invalid totp setup response: %+v", setupResp)
	}

	code, err := GenerateTOTPCode(setupResp.Secret, time.Now())
	if err != nil {
		t.Fatalf("GenerateTOTPCode: %v", err)
	}
	enableBody, _ := json.Marshal(map[string]string{"code": code})
	enableReq := httptest.NewRequest(http.MethodPost, "/api/auth/totp/enable", bytes.NewReader(enableBody))
	enableReq.AddCookie(cookie1)
	enableRec := httptest.NewRecorder()
	r.ServeHTTP(enableRec, enableReq)
	if enableRec.Code != http.StatusOK {
		t.Fatalf("totp enable failed: %d %s", enableRec.Code, enableRec.Body.String())
	}

	// Login without TOTP -> totpRequired: true
	challengeRec := doLogin("password1234", "", "Chrome", "10.0.0.30")
	if challengeRec.Code != http.StatusOK {
		t.Fatalf("expected 200 challenge, got %d", challengeRec.Code)
	}
	var challengeResp struct {
		Authenticated bool `json:"authenticated"`
		TOTPRequired  bool `json:"totpRequired"`
	}
	_ = json.Unmarshal(challengeRec.Body.Bytes(), &challengeResp)
	if challengeResp.Authenticated || !challengeResp.TOTPRequired {
		t.Fatalf("expected totpRequired=true, got %+v", challengeResp)
	}

	// Login with valid TOTP -> authenticated: true
	okTotpRec := doLogin("password1234", code, "Chrome", "10.0.0.30")
	if okTotpRec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid totp, got %d: %s", okTotpRec.Code, okTotpRec.Body.String())
	}
	var okTotpResp struct {
		Authenticated bool `json:"authenticated"`
	}
	_ = json.Unmarshal(okTotpRec.Body.Bytes(), &okTotpResp)
	if !okTotpResp.Authenticated {
		t.Fatalf("expected authenticated=true with valid totp")
	}

	// Disable TOTP
	disableBody, _ := json.Marshal(map[string]string{"currentPassword": "password1234"})
	disableReq := httptest.NewRequest(http.MethodPost, "/api/auth/totp/disable", bytes.NewReader(disableBody))
	disableReq.AddCookie(cookie1)
	disableRec := httptest.NewRecorder()
	r.ServeHTTP(disableRec, disableReq)
	if disableRec.Code != http.StatusOK {
		t.Fatalf("totp disable failed: %d %s", disableRec.Code, disableRec.Body.String())
	}
}
