package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// MinSecretBytes enforces at least 256-bit entropy for HS256 (RFC 7518 Section 3.2).
	MinSecretBytes = 32

	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"

	DefaultLeeway = 30 * time.Second
)

var (
	ErrWeakSecret       = errors.New("jwt secret must be at least 32 bytes")
	ErrInvalidConfig    = errors.New("invalid jwt configuration")
	ErrInvalidToken     = errors.New("invalid or expired token")
	ErrInvalidTokenType = errors.New("unexpected token type")
)

type Config struct {
	Secret     string
	Issuer     string
	Audience   string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	Leeway     time.Duration
}

type Claims struct {
	UserID    uint   `json:"uid"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	TokenType string `json:"token_type"`
	FamilyID  string `json:"fid,omitempty"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret     []byte
	issuer     string
	audience   string
	accessTTL  time.Duration
	refreshTTL time.Duration
	leeway     time.Duration
}

func NewManager(cfg Config) (*Manager, error) {
	if len(cfg.Secret) < MinSecretBytes {
		return nil, ErrWeakSecret
	}
	if strings.TrimSpace(cfg.Issuer) == "" || strings.TrimSpace(cfg.Audience) == "" {
		return nil, fmt.Errorf("%w: issuer and audience are required", ErrInvalidConfig)
	}
	if cfg.AccessTTL <= 0 || cfg.RefreshTTL <= 0 {
		return nil, fmt.Errorf("%w: access and refresh TTL must be positive", ErrInvalidConfig)
	}

	leeway := cfg.Leeway
	if leeway < 0 {
		leeway = 0
	}
	if leeway == 0 {
		leeway = DefaultLeeway
	}

	secretCopy := make([]byte, len(cfg.Secret))
	copy(secretCopy, cfg.Secret)

	return &Manager{
		secret:     secretCopy,
		issuer:     cfg.Issuer,
		audience:   cfg.Audience,
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
		leeway:     leeway,
	}, nil
}

func (m *Manager) GenerateAccessToken(userID uint, username, role string) (string, *Claims, error) {
	return m.sign(userID, username, role, TokenTypeAccess, "", m.accessTTL)
}

func (m *Manager) GenerateRefreshToken(userID uint, username, role, familyID string) (string, *Claims, error) {
	if familyID == "" {
		var err error
		familyID, err = NewRandomID()
		if err != nil {
			return "", nil, fmt.Errorf("generate token family id: %w", err)
		}
	}
	return m.sign(userID, username, role, TokenTypeRefresh, familyID, m.refreshTTL)
}

func (m *Manager) sign(userID uint, username, role, tokenType, familyID string, ttl time.Duration) (string, *Claims, error) {
	jti, err := NewRandomID()
	if err != nil {
		return "", nil, fmt.Errorf("generate jti: %w", err)
	}

	now := time.Now().UTC()
	claims := &Claims{
		UserID:    userID,
		Username:  username,
		Role:      role,
		TokenType: tokenType,
		FamilyID:  familyID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%s:%d", role, userID),
			Audience:  jwt.ClaimStrings{m.audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        jti,
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(m.secret)
	if err != nil {
		return "", nil, err
	}

	return signed, claims, nil
}

// ParseAndValidate verifies signature, algorithm, standard claims, and expected token type.
func (m *Manager) ParseAndValidate(tokenString, expectedType string) (*Claims, error) {
	claims := new(Claims)
	parsed, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("%w: unexpected signing method %s", ErrInvalidToken, t.Method.Alg())
		}
		return m.secret, nil
	}, m.ParserOptions()...)
	if err != nil || !parsed.Valid {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	if claims.TokenType != expectedType {
		return nil, ErrInvalidTokenType
	}
	if claims.ID == "" || claims.Subject == "" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// ParserOptions returns strict RFC 7519 / RFC 8725 parser options shared with HTTP middleware.
func (m *Manager) ParserOptions() []jwt.ParserOption {
	return []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithAudience(m.audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(m.leeway),
	}
}

func (m *Manager) SigningSecret() []byte {
	out := make([]byte, len(m.secret))
	copy(out, m.secret)
	return out
}

func (m *Manager) AccessTTL() time.Duration {
	return m.accessTTL
}

func (m *Manager) RefreshTTL() time.Duration {
	return m.refreshTTL
}

// HashToken returns a SHA-256 hex digest so raw refresh tokens are never stored in the database.
func HashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// NewRandomID generates a 128-bit cryptographically secure random hex identifier.
func NewRandomID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
