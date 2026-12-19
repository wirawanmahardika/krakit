package auth

import (
	"errors"
	"krakit-backend/internal/platform/httpx"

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
	if req.Username == s.cfg.AdminUser && req.Password == s.cfg.AdminPassword {
		return httpx.CreateJwtToken(0, req.Username, "admin", s.cfg.JWTSecret)
	}

	userFromDB, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", fiber.NewError(fiber.StatusUnauthorized, "akun anda tidak terdaftar")
		}
		return "", "", err
	}

	if userFromDB.Username == req.Username && userFromDB.Password == req.Password {
		return httpx.CreateJwtToken(userFromDB.ID, userFromDB.Username, "client", s.cfg.JWTSecret)
	}

	return "", "", fiber.NewError(fiber.StatusUnauthorized, "password salah")
}
