package tutorialtambahan

import (
	"errors"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Service interface {
	CreateOne(item *TutorialTambahan) error
	GetMany(userID uint, tutorialID int, role string) ([]TutorialTambahan, error)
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
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" || item.IdTutorial == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "name dan id_tutorial wajib diisi")
	}

	cleanLink, err := validateSafeHTTPURL(item.Link)
	if err != nil {
		return err
	}
	item.Link = cleanLink

	return s.repo.Create(item)
}

func (s *service) GetMany(userID uint, tutorialID int, role string) ([]TutorialTambahan, error) {
	var (
		items []TutorialTambahan
		err   error
	)

	if role == "admin" {
		items, err = s.repo.FindByTutorialID(tutorialID)
	} else {
		items, err = s.repo.FindByUserAndTutorialID(userID, tutorialID)
	}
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
	err := s.repo.Delete(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "Tutorial tambahan tidak ditemukan")
	}
	return err
}

func (s *service) Update(id uint, req *UpdateTutorialTambahanRequest) error {
	fields := make(map[string]any, 2)
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return fiber.NewError(fiber.StatusBadRequest, "name tidak boleh kosong")
		}
		fields["name"] = trimmed
	}
	if req.Link != nil {
		cleanLink, err := validateSafeHTTPURL(*req.Link)
		if err != nil {
			return err
		}
		fields["link"] = cleanLink
	}
	if len(fields) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "tidak ada field yang diupdate")
	}
	err := s.repo.Update(id, fields)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "Tutorial tambahan tidak ditemukan")
	}
	return err
}

func validateSafeHTTPURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fiber.NewError(fiber.StatusBadRequest, "link wajib diisi")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return "", fiber.NewError(fiber.StatusBadRequest, "link harus berupa URL http:// atau https:// yang valid")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fiber.NewError(fiber.StatusBadRequest, "link harus menggunakan protokol http:// atau https://")
	}
	return trimmed, nil
}
