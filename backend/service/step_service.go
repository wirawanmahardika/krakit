package service

import (
	"errors"
	"krakit-backend/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type StepService interface {
	CreateOne(step *model.Step) error
	GetOne(id_user uint, id_step int, role string) (*model.Step, error)
	GetMany(id_user uint) ([]model.Step, error)
	AdminGetMany(join bool) ([]model.Step, error)
	Delete(id_step int) error
	Update(id uint, body map[string]any) error
}

func NewStepService(db *gorm.DB) StepService {
	return &StepServiceImpl{db: db}
}

type StepServiceImpl struct {
	db *gorm.DB
}

func (service *StepServiceImpl) CreateOne(step *model.Step) error {
	return service.db.Create(step).Error
}

func (service *StepServiceImpl) GetOne(id_user uint, id_step int, role string) (*model.Step, error) {
	step := new(model.Step)
	if role == "admin" {
		if err := service.db.Take(step, "id = ?", id_step).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return step, fiber.NewError(404, "Step tidak ditemukan")
			}
			return step, err
		}
		return step, nil
	}

	if err := service.db.Take(step, "id_user = ? AND id = ?", id_user, id_step).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return step, fiber.NewError(404, "Step tidak ditemukan")
		}
		return step, err
	}
	return step, nil
}

func (service *StepServiceImpl) GetMany(id_user uint) ([]model.Step, error) {
	steps := []model.Step{}
	if err := service.db.
		Joins("JOIN users ON users.id = steps.id_user").
		Where("users.id = ?", id_user).
		Find(&steps).Error; err != nil {
		return steps, err
	}

	if len(steps) == 0 {
		return steps, fiber.NewError(404, "Step tidak ditemukan")
	}

	return steps, nil
}

func (service *StepServiceImpl) AdminGetMany(join bool) ([]model.Step, error) {
	steps := []model.Step{}

	if join {
		if err := service.db.Preload("User").Find(&steps).Error; err != nil {
			return steps, err
		}
	} else {
		if err := service.db.Find(&steps).Error; err != nil {
			return steps, err
		}
	}

	if len(steps) == 0 {
		return steps, fiber.NewError(404, "Step tidak ditemukan")
	}
	return steps, nil
}

func (service *StepServiceImpl) Delete(id_step int) error {
	return service.db.Delete(&model.Step{}, id_step).Error
}

func (service *StepServiceImpl) Update(id uint, body map[string]any) error {
	return service.db.Model(&model.Step{ID: id}).Updates(body).Error
}
