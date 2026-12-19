package service

import (
	"errors"
	"krakit-backend/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type TutorialTambahanService interface {
	CreateOne(tutorial *model.TutorialTambahan) error
	GetMany(id_tutorial int) ([]model.TutorialTambahan, error)
	AdminGetOne(id int) (*model.TutorialTambahan, error)
	AdminGetMany() ([]model.TutorialTambahan, error)
	Delete(id_tutorial int) error
	Update(id uint, body map[string]any) error
}

func NewTutorialTambahanService(db *gorm.DB) TutorialTambahanService {
	return &TutorialTambahanServiceImpl{db: db}
}

type TutorialTambahanServiceImpl struct {
	db *gorm.DB
}

func (service *TutorialTambahanServiceImpl) CreateOne(tutorial *model.TutorialTambahan) error {
	return service.db.Create(tutorial).Error
}

func (service *TutorialTambahanServiceImpl) GetMany(id_tutorial int) ([]model.TutorialTambahan, error) {
	tutorials := []model.TutorialTambahan{}
	if err := service.db.
		Where("id_tutorial = ?", id_tutorial).
		Order("tutorial_tambahans.created_at").
		Find(&tutorials).
		Error; err != nil {
		return tutorials, err
	}

	if len(tutorials) == 0 {
		return tutorials, fiber.NewError(404, "Tutorial tambahan tidak ditemukan")
	}

	return tutorials, nil
}

func (service *TutorialTambahanServiceImpl) AdminGetOne(id int) (*model.TutorialTambahan, error) {
	tutorial := new(model.TutorialTambahan)
	if err := service.db.Take(&tutorial, "tutorial_tambahans.id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tutorial, fiber.NewError(404, "Tutorial tambahan tidak ditemukan")
		}
		return tutorial, err
	}

	return tutorial, nil
}

func (service *TutorialTambahanServiceImpl) AdminGetMany() ([]model.TutorialTambahan, error) {
	tutorials := []model.TutorialTambahan{}
	if err := service.db.Preload("Tutorial").Find(&tutorials).Error; err != nil {
		return tutorials, err
	} else if len(tutorials) == 0 {
		return tutorials, fiber.NewError(404, "Tutorial tambahan tidak ditemukan")
	}

	return tutorials, nil
}

func (service *TutorialTambahanServiceImpl) Delete(id_tutorial int) error {
	return service.db.Delete(&model.TutorialTambahan{}, id_tutorial).Error
}

func (service *TutorialTambahanServiceImpl) Update(id uint, body map[string]any) error {
	return service.db.Model(&model.TutorialTambahan{ID: id}).Updates(body).Error
}
