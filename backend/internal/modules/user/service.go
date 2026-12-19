package user

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Service interface {
	CreateUser(user *User) error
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

func (s *service) CreateUser(user *User) error {
	return s.repo.Create(user)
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
	return s.repo.Delete(id)
}

func (s *service) Update(id int, req *UpdateUserRequest) error {
	fields := req.ToFields()
	if len(fields) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "tidak ada field yang diupdate")
	}
	return s.repo.Update(id, fields)
}
