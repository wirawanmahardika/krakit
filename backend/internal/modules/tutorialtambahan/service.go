package tutorialtambahan

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Service interface {
	CreateOne(item *TutorialTambahan) error
	GetMany(tutorialID int) ([]TutorialTambahan, error)
	AdminGetOne(id int) (*TutorialTambahan, error)
	AdminGetMany() ([]TutorialTambahan, error)
	Delete(id int) error
	Update(id uint, req *UpdateTutorialTambahanRequest) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateOne(item *TutorialTambahan) error {
	return s.repo.Create(item)
}

func (s *service) GetMany(tutorialID int) ([]TutorialTambahan, error) {
	items, err := s.repo.FindByTutorialID(tutorialID)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return items, fiber.NewError(fiber.StatusNotFound, "Tutorial tambahan tidak ditemukan")
	}

	return items, nil
}

func (s *service) AdminGetOne(id int) (*TutorialTambahan, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "Tutorial tambahan tidak ditemukan")
		}
		return nil, err
	}

	return item, nil
}

func (s *service) AdminGetMany() ([]TutorialTambahan, error) {
	items, err := s.repo.FindAllWithTutorial()
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return items, fiber.NewError(fiber.StatusNotFound, "Tutorial tambahan tidak ditemukan")
	}

	return items, nil
}

func (s *service) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *service) Update(id uint, req *UpdateTutorialTambahanRequest) error {
	fields := req.ToFields()
	if len(fields) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "tidak ada field yang diupdate")
	}
	return s.repo.Update(id, fields)
}
