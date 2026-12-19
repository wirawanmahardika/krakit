package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"krakit-backend/internal/config"
	"krakit-backend/internal/platform/token"
	"krakit-backend/internal/server"
)

func newTestConfig() *config.AppConfig {
	return &config.AppConfig{
		ServerAddr:     "localhost:3000",
		AdminUser:      "admin",
		AdminPassword:  "secret-password",
		JWTSecret:      "0123456789abcdef0123456789abcdef",
		JWTIssuer:      "krakit-api",
		JWTAudience:    "krakit-client",
		JWTAccessTTL:   15 * time.Minute,
		JWTRefreshTTL:  7 * 24 * time.Hour,
		CookieSecure:   false,
		CookieSameSite: "Lax",
		CORSOrigins:    []string{"http://localhost:4000"},
	}
}

func TestServerRejectsWeakJWTSecret(t *testing.T) {
	cfg := newTestConfig()
	cfg.JWTSecret = "weak"
	if _, err := server.New(cfg, nil, nil); err == nil {
		t.Fatal("expected server.New to reject weak JWT secret")
	}
}

func TestMiddlewareGuardsAndTokenSecurity(t *testing.T) {
	cfg := newTestConfig()
	srv, err := server.New(cfg, nil, nil)
	if err != nil {
		t.Fatalf("server.New failed: %v", err)
	}

	tm, err := token.NewManager(cfg.TokenConfig())
	if err != nil {
		t.Fatalf("token.NewManager failed: %v", err)
	}

	// 1. Empty admin env should NEVER allow empty credentials to log in as admin
	emptyAdminCfg := newTestConfig()
	emptyAdminCfg.AdminUser = ""
	emptyAdminCfg.AdminPassword = ""
	emptyAdminServer, err := server.New(emptyAdminCfg, nil, nil)
	if err != nil {
		t.Fatalf("emptyAdminServer init failed: %v", err)
	}

	emptyBody, _ := json.Marshal(map[string]string{
		"username": "",
		"password": "",
	})
	emptyReq := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(emptyBody))
	emptyReq.Header.Set("Content-Type", "application/json")
	emptyResp, err := emptyAdminServer.Test(emptyReq)
	if err != nil {
		t.Fatalf("empty login request failed: %v", err)
	}
	if emptyResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on empty credentials, got %d", emptyResp.StatusCode)
	}

	// 2. Protected route without token should return 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/steps", nil)
	unauthResp, err := srv.Test(unauthReq)
	if err != nil {
		t.Fatalf("unauth request failed: %v", err)
	}
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /steps without token, got %d", unauthResp.StatusCode)
	}

	// 3. Refresh token presented as Bearer access token MUST be rejected with 401
	refreshTok, _, err := tm.GenerateRefreshToken(1, "client-user", "client", "")
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}
	subReq := httptest.NewRequest(http.MethodGet, "/steps", nil)
	subReq.Header.Set("Authorization", "Bearer "+refreshTok)
	subResp, err := srv.Test(subReq)
	if err != nil {
		t.Fatalf("refresh-as-access request failed: %v", err)
	}
	if subResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 when refresh token is used on protected route, got %d", subResp.StatusCode)
	}

	// 4. Admin route with client access token should return 403 Forbidden
	clientToken, _, err := tm.GenerateAccessToken(1, "client-user", "client")
	if err != nil {
		t.Fatalf("failed to create client access token: %v", err)
	}
	adminReq := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	adminReq.Header.Set("Authorization", "Bearer "+clientToken)
	adminResp, err := srv.Test(adminReq)
	if err != nil {
		t.Fatalf("admin request failed: %v", err)
	}
	if adminResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on /admin/users with client token, got %d", adminResp.StatusCode)
	}
}
