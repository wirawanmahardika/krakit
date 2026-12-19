package token_test

import (
	"errors"
	"testing"
	"time"

	"krakit-backend/internal/platform/token"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "0123456789abcdef0123456789abcdef" // 32 bytes (256-bit)

func newTestManager(t *testing.T) *token.Manager {
	t.Helper()
	m, err := token.NewManager(token.Config{
		Secret:     testSecret,
		Issuer:     "krakit-api",
		Audience:   "krakit-client",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
		Leeway:     5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	return m
}

func TestNewManagerRejectsWeakSecret(t *testing.T) {
	_, err := token.NewManager(token.Config{
		Secret:     "too-short-secret",
		Issuer:     "krakit-api",
		Audience:   "krakit-client",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour,
	})
	if !errors.Is(err, token.ErrWeakSecret) {
		t.Fatalf("expected ErrWeakSecret, got %v", err)
	}
}

func TestGenerateAndValidateAccessAndRefreshTokens(t *testing.T) {
	m := newTestManager(t)

	accessStr, accessClaims, err := m.GenerateAccessToken(42, "joko", "client")
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}
	parsedAccess, err := m.ParseAndValidate(accessStr, token.TokenTypeAccess)
	if err != nil {
		t.Fatalf("ParseAndValidate access failed: %v", err)
	}
	if parsedAccess.UserID != 42 || parsedAccess.Username != "joko" || parsedAccess.Role != "client" {
		t.Fatalf("unexpected access claims: %+v", parsedAccess)
	}
	if parsedAccess.Subject != "client:42" || parsedAccess.ID != accessClaims.ID || parsedAccess.ID == "" {
		t.Fatalf("missing standard registered claims: %+v", parsedAccess)
	}

	// Token substitution: refresh token must NOT validate as access token
	refreshStr, refreshClaims, err := m.GenerateRefreshToken(42, "joko", "client", "")
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}
	if refreshClaims.FamilyID == "" {
		t.Fatal("expected non-empty FamilyID on refresh token")
	}
	if _, err := m.ParseAndValidate(refreshStr, token.TokenTypeAccess); !errors.Is(err, token.ErrInvalidTokenType) {
		t.Fatalf("expected ErrInvalidTokenType when using refresh token as access, got %v", err)
	}
	if _, err := m.ParseAndValidate(accessStr, token.TokenTypeRefresh); !errors.Is(err, token.ErrInvalidTokenType) {
		t.Fatalf("expected ErrInvalidTokenType when using access token as refresh, got %v", err)
	}
}

func TestRejectAlgorithmConfusionAndInvalidClaims(t *testing.T) {
	m := newTestManager(t)
	now := time.Now().UTC()

	// 1. Algorithm confusion: HS512 instead of pinned HS256
	hs512Claims := &token.Claims{
		UserID:    1,
		Username:  "admin",
		Role:      "admin",
		TokenType: token.TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "krakit-api",
			Subject:   "admin:0",
			Audience:  jwt.ClaimStrings{"krakit-client"},
			ExpiresAt: jwt.NewNumericDate(now.Add(10 * time.Minute)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        "jti-hs512",
		},
	}
	hs512Token, err := jwt.NewWithClaims(jwt.SigningMethodHS512, hs512Claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("sign HS512 failed: %v", err)
	}
	if _, err := m.ParseAndValidate(hs512Token, token.TokenTypeAccess); err == nil {
		t.Fatal("expected HS512 token to be rejected when HS256 is pinned")
	}

	// 2. alg: none token
	noneToken, err := jwt.NewWithClaims(jwt.SigningMethodNone, hs512Claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign none failed: %v", err)
	}
	if _, err := m.ParseAndValidate(noneToken, token.TokenTypeAccess); err == nil {
		t.Fatal("expected alg=none token to be rejected")
	}

	// 3. Wrong issuer
	wrongIssuer := *hs512Claims
	wrongIssuer.Issuer = "evil-issuer"
	wrongIssuerStr, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, &wrongIssuer).SignedString([]byte(testSecret))
	if _, err := m.ParseAndValidate(wrongIssuerStr, token.TokenTypeAccess); err == nil {
		t.Fatal("expected wrong issuer token to be rejected")
	}

	// 4. Wrong audience
	wrongAud := *hs512Claims
	wrongAud.Audience = jwt.ClaimStrings{"other-app"}
	wrongAudStr, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, &wrongAud).SignedString([]byte(testSecret))
	if _, err := m.ParseAndValidate(wrongAudStr, token.TokenTypeAccess); err == nil {
		t.Fatal("expected wrong audience token to be rejected")
	}

	// 5. Expired token (beyond leeway)
	expired := *hs512Claims
	expired.ExpiresAt = jwt.NewNumericDate(now.Add(-2 * time.Minute))
	expiredStr, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, &expired).SignedString([]byte(testSecret))
	if _, err := m.ParseAndValidate(expiredStr, token.TokenTypeAccess); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}
