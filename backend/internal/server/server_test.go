package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"krakit-backend/internal/config"
	"krakit-backend/internal/platform/token"
	"krakit-backend/internal/server"
)

func newTestConfig() *config.AppConfig {
	return &config.AppConfig{
		ServerAddr:    "localhost:3000",
		AdminUser:     "admin",
		AdminPassword: "secret-password",
		JWTSecret:     "test-secret",
		CORSOrigins:   []string{"http://localhost:4000"},
	}
}

func TestPublicLoginAdminAndMiddlewareGuards(t *testing.T) {
	cfg := newTestConfig()
	srv := server.New(cfg, nil, nil)

	// 1. Public /login should work for admin without JWT
	body, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": "secret-password",
	})
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := srv.Test(req)
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on admin login, got %d", resp.StatusCode)
	}

	// 2. Empty admin env should NEVER allow empty credentials to log in as admin
	emptyAdminCfg := newTestConfig()
	emptyAdminCfg.AdminUser = ""
	emptyAdminCfg.AdminPassword = ""
	emptyAdminServer := server.New(emptyAdminCfg, nil, nil)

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

	// 3. Protected route without token should return 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/steps", nil)
	unauthResp, err := srv.Test(unauthReq)
	if err != nil {
		t.Fatalf("unauth request failed: %v", err)
	}
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /steps without token, got %d", unauthResp.StatusCode)
	}

	// 4. Admin route with client token should return 401
	clientToken, _, err := token.Sign(1, "client-user", "client", cfg.JWTSecret)
	if err != nil {
		t.Fatalf("failed to create client token: %v", err)
	}
	adminReq := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	adminReq.Header.Set("Authorization", "Bearer "+clientToken)
	adminResp, err := srv.Test(adminReq)
	if err != nil {
		t.Fatalf("admin request failed: %v", err)
	}
	if adminResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /admin/users with client token, got %d", adminResp.StatusCode)
	}
}
