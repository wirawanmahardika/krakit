package user

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	minPasswordLength      = 8
	maxBcryptPasswordBytes = 72
)

type Service interface {
	CreateUser(req *CreateUserRequest) error
	GetOne(id int) (*User, error)
	GetMany() ([]User, error)
	Delete(id int) error
	Update(id int, req *UpdateUserRequest) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateUser(req *CreateUserRequest) error {
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "username dan password wajib diisi")
	}

	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		return err
	}

	u := &User{
		Username: username,
		Password: hashedPassword,
	}
	return s.repo.Create(u)
}

func (s *service) GetOne(id int) (*User, error) {
	u, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "User tidak ditemukan")
		}
		return nil, err
	}
	return u, nil
}

func (s *service) GetMany() ([]User, error) {
	users, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	if len(users) == 0 {
		return users, fiber.NewError(fiber.StatusNotFound, "Users tidak tersedia")
	}

	return users, nil
}

func (s *service) Delete(id int) error {
	err := s.repo.Delete(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "User tidak ditemukan")
	}
	return err
}

func (s *service) Update(id int, req *UpdateUserRequest) error {
	fields := make(map[string]any, 2)
	revokeSessions := false

	if req.Username != nil {
		trimmed := strings.TrimSpace(*req.Username)
		if trimmed != "" {
			fields["username"] = trimmed
		}
	}

	if req.Password != nil && *req.Password != "" {
		hashedPassword, err := hashPassword(*req.Password)
		if err != nil {
			return err
		}
		fields["password"] = hashedPassword
		revokeSessions = true
	}

	if len(fields) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "tidak ada field yang diupdate")
	}

	err := s.repo.Update(id, fields, revokeSessions)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "User tidak ditemukan")
	}
	return err
}

func hashPassword(raw string) (string, error) {
	if len(raw) < minPasswordLength {
		return "", fiber.NewError(fiber.StatusBadRequest, "password minimal 8 karakter")
	}
	if len([]byte(raw)) > maxBcryptPasswordBytes {
		return "", fiber.NewError(fiber.StatusBadRequest, "password maksimal 72 byte")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}
