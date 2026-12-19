package step

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Service interface {
	CreateOne(step *Step) error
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

func (s *service) CreateOne(step *Step) error {
	return s.repo.Create(step)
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
	return s.repo.Delete(stepID)
}

func (s *service) Update(id uint, req *UpdateStepRequest) error {
	fields := req.ToFields()
	if len(fields) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "tidak ada field yang diupdate")
	}
	return s.repo.Update(id, fields)
}
