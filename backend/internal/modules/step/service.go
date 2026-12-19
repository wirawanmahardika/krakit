package step

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Service interface {
	CreateOne(req *CreateStepRequest) error
	GetOne(userID uint, stepID int, role string) (*Step, error)
	GetMany(userID uint) ([]Step, error)
	AdminGetMany(join bool) ([]Step, error)
	Delete(stepID int) error
	Update(id uint, req *UpdateStepRequest) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateOne(req *CreateStepRequest) error {
	name := strings.TrimSpace(req.Name)
	if name == "" || req.IdUser == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "name dan id_user wajib diisi")
	}
	return s.repo.Create(&Step{
		IdUser: req.IdUser,
		Name:   name,
		Status: req.Status,
	})
}

func (s *service) GetOne(userID uint, stepID int, role string) (*Step, error) {
	var (
		result *Step
		err    error
	)

	if role == "admin" {
		result, err = s.repo.FindByID(stepID)
	} else {
		result, err = s.repo.FindByUserAndID(userID, stepID)
	}

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "Step tidak ditemukan")
		}
		return nil, err
	}

	return result, nil
}

func (s *service) GetMany(userID uint) ([]Step, error) {
	steps, err := s.repo.FindByUser(userID)
	if err != nil {
		return nil, err
	}

	if len(steps) == 0 {
		return steps, fiber.NewError(fiber.StatusNotFound, "Step tidak ditemukan")
	}

	return steps, nil
}

func (s *service) AdminGetMany(join bool) ([]Step, error) {
	steps, err := s.repo.FindAll(join)
	if err != nil {
		return nil, err
	}

	if len(steps) == 0 {
		return steps, fiber.NewError(fiber.StatusNotFound, "Step tidak ditemukan")
	}

	return steps, nil
}

func (s *service) Delete(stepID int) error {
	err := s.repo.Delete(stepID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "Step tidak ditemukan")
	}
	return err
}

func (s *service) Update(id uint, req *UpdateStepRequest) error {
	fields := req.ToFields()
	if nameRaw, ok := fields["name"]; ok {
		trimmed := strings.TrimSpace(nameRaw.(string))
		if trimmed == "" {
			return fiber.NewError(fiber.StatusBadRequest, "name tidak boleh kosong")
		}
		fields["name"] = trimmed
	}
	if len(fields) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "tidak ada field yang diupdate")
	}
	err := s.repo.Update(id, fields)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "Step tidak ditemukan")
	}
	return err
}
