package auth

import (
	"crypto/subtle"
	"errors"
	"strings"

	"krakit-backend/internal/platform/token"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Service interface {
	Login(req *LoginRequest) (string, string, error)
}

type Config struct {
	AdminUser     string
	AdminPassword string
	JWTSecret     string
}

type service struct {
	repo Repository
	cfg  Config
}

func NewService(repo Repository, cfg Config) Service {
	return &service{
		repo: repo,
		cfg:  cfg,
	}
}

func (s *service) Login(req *LoginRequest) (string, string, error) {
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		return "", "", fiber.NewError(fiber.StatusBadRequest, "username dan password wajib diisi")
	}

	if s.cfg.AdminUser != "" && s.cfg.AdminPassword != "" &&
		constantTimeEqual(req.Username, s.cfg.AdminUser) &&
		constantTimeEqual(req.Password, s.cfg.AdminPassword) {
		return token.Sign(0, req.Username, "admin", s.cfg.JWTSecret)
	}

	userFromDB, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", fiber.NewError(fiber.StatusUnauthorized, "akun anda tidak terdaftar")
		}
		return "", "", err
	}

	if constantTimeEqual(userFromDB.Password, req.Password) {
		return token.Sign(userFromDB.ID, userFromDB.Username, "client", s.cfg.JWTSecret)
	}

	return "", "", fiber.NewError(fiber.StatusUnauthorized, "password salah")
}

func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
