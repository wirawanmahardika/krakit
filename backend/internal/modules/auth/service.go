package auth

import (
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"krakit-backend/internal/platform/token"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// dummyBcryptHash is used when a username is not found so login latency remains
// consistent and does not leak account existence via timing side-channels.
var dummyBcryptHash = []byte("$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy")

const invalidCredentialsMsg = "username atau password salah"

type Service interface {
	Login(req *LoginRequest) (*TokenPair, error)
	Refresh(rawRefreshToken string) (*TokenPair, error)
	Logout(rawRefreshToken string) error
}

type Config struct {
	AdminUser      string
	AdminPassword  string
	CookieSecure   bool
	CookieSameSite string
	AllowedOrigins []string
}

type service struct {
	repo   Repository
	tokens *token.Manager
	cfg    Config
}

func NewService(repo Repository, tokens *token.Manager, cfg Config) Service {
	return &service{
		repo:   repo,
		tokens: tokens,
		cfg:    cfg,
	}
}

func (s *service) Login(req *LoginRequest) (*TokenPair, error) {
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		return nil, fiber.NewError(fiber.StatusBadRequest, "username dan password wajib diisi")
	}

	if s.cfg.AdminUser != "" && s.cfg.AdminPassword != "" &&
		constantTimeEqual(req.Username, s.cfg.AdminUser) &&
		verifyAdminPassword(s.cfg.AdminPassword, req.Password) {
		return s.issueTokenPair(0, req.Username, "admin")
	}

	userFromDB, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyBcryptHash, []byte(req.Password))
			return nil, fiber.NewError(fiber.StatusUnauthorized, invalidCredentialsMsg)
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userFromDB.Password), []byte(req.Password)); err != nil {
		return nil, fiber.NewError(fiber.StatusUnauthorized, invalidCredentialsMsg)
	}

	return s.issueTokenPair(userFromDB.ID, userFromDB.Username, "client")
}

func (s *service) Refresh(rawRefreshToken string) (*TokenPair, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "refresh token tidak ditemukan")
	}

	claims, err := s.tokens.ParseAndValidate(rawRefreshToken, token.TokenTypeRefresh)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "refresh token tidak valid atau kedaluwarsa")
	}

	stored, err := s.repo.FindRefreshTokenByHash(token.HashToken(rawRefreshToken))
	if err != nil {
		if errors.Is(err, ErrRefreshTokenNotFound) {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "sesi tidak ditemukan, silakan login ulang")
		}
		return nil, err
	}

	// Reuse detection: if an already-revoked refresh token is presented again,
	// revoke the entire token family immediately to mitigate token theft.
	if stored.RevokedAt != nil {
		_ = s.repo.RevokeTokenFamily(stored.FamilyID)
		return nil, fiber.NewError(fiber.StatusUnauthorized, "refresh token telah dicabut, silakan login ulang")
	}

	if time.Now().UTC().After(stored.ExpiresAt) {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "refresh token sudah kedaluwarsa")
	}

	if stored.JTI != claims.ID || stored.FamilyID != claims.FamilyID {
		_ = s.repo.RevokeTokenFamily(stored.FamilyID)
		return nil, fiber.NewError(fiber.StatusUnauthorized, "refresh token tidak cocok")
	}

	// Ensure deleted client accounts cannot keep minting access tokens.
	if stored.Role == "client" && stored.UserID > 0 {
		exists, err := s.repo.UserExists(stored.UserID)
		if err != nil {
			return nil, err
		}
		if !exists {
			_ = s.repo.RevokeTokenFamily(stored.FamilyID)
			return nil, fiber.NewError(fiber.StatusUnauthorized, "akun tidak ditemukan, silakan login ulang")
		}
	}

	accessToken, _, err := s.tokens.GenerateAccessToken(stored.UserID, stored.Username, stored.Role)
	if err != nil {
		return nil, err
	}

	newRefreshToken, newRefreshClaims, err := s.tokens.GenerateRefreshToken(
		stored.UserID,
		stored.Username,
		stored.Role,
		stored.FamilyID,
	)
	if err != nil {
		return nil, err
	}

	nextRecord := &RefreshToken{
		TokenHash: token.HashToken(newRefreshToken),
		JTI:       newRefreshClaims.ID,
		FamilyID:  newRefreshClaims.FamilyID,
		UserID:    stored.UserID,
		Username:  stored.Username,
		Role:      stored.Role,
		ExpiresAt: newRefreshClaims.ExpiresAt.Time.UTC(),
	}

	if err := s.repo.RotateRefreshToken(stored.ID, newRefreshClaims.ID, nextRecord); err != nil {
		if errors.Is(err, ErrRefreshTokenReuse) {
			_ = s.repo.RevokeTokenFamily(stored.FamilyID)
			return nil, fiber.NewError(fiber.StatusUnauthorized, "refresh token telah digunakan, silakan login ulang")
		}
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		Role:         stored.Role,
		ExpiresIn:    int64(s.tokens.AccessTTL().Seconds()),
	}, nil
}

func (s *service) Logout(rawRefreshToken string) error {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil
	}
	return s.repo.RevokeRefreshTokenByHash(token.HashToken(rawRefreshToken))
}

func (s *service) issueTokenPair(userID uint, username, role string) (*TokenPair, error) {
	accessToken, _, err := s.tokens.GenerateAccessToken(userID, username, role)
	if err != nil {
		return nil, err
	}

	refreshToken, refreshClaims, err := s.tokens.GenerateRefreshToken(userID, username, role, "")
	if err != nil {
		return nil, err
	}

	record := &RefreshToken{
		TokenHash: token.HashToken(refreshToken),
		JTI:       refreshClaims.ID,
		FamilyID:  refreshClaims.FamilyID,
		UserID:    userID,
		Username:  username,
		Role:      role,
		ExpiresAt: refreshClaims.ExpiresAt.Time.UTC(),
	}

	if err := s.repo.CreateRefreshToken(record); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Role:         role,
		ExpiresIn:    int64(s.tokens.AccessTTL().Seconds()),
	}, nil
}

func verifyAdminPassword(configured, provided string) bool {
	if strings.HasPrefix(configured, "$2a$") || strings.HasPrefix(configured, "$2b$") || strings.HasPrefix(configured, "$2y$") {
		return bcrypt.CompareHashAndPassword([]byte(configured), []byte(provided)) == nil
	}
	return constantTimeEqual(configured, provided)
}

func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
