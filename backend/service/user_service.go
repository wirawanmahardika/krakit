package service

import (
	"errors"
	"krakit-backend/model"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type UserService interface {
	CreateUser(user *model.User) error
	GetOne(id int) (*model.User, error)
	GetMany() ([]model.User, error)
	Delete(id int) error
	Update(id int, user *model.User) error
}

func NewUserService(db *gorm.DB) UserService {
	return &UserServiceImpl{db: db}
}

type UserServiceImpl struct {
	db *gorm.DB
}

func (service *UserServiceImpl) CreateUser(user *model.User) error {
	return service.db.Create(user).Error
}

func (service *UserServiceImpl) GetOne(id int) (*model.User, error) {
	user := new(model.User)
	if err := service.db.Take(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return user, fiber.NewError(404, "User tidak ditemukan")
		}
		return user, err
	}
	return user, nil
}

func (service *UserServiceImpl) GetMany() ([]model.User, error) {
	var users []model.User
	if err := service.db.Order("id").Find(&users).Error; err != nil {
		return users, err
	}

	if len(users) == 0 {
		return users, fiber.NewError(404, "Users tidak tersedia")
	}

	return users, nil
}

func (service *UserServiceImpl) Delete(id int) error {
	return service.db.Delete(&model.User{}, id).Error
}

func (service *UserServiceImpl) Update(id int, user *model.User) error {
	return service.db.Model(&model.User{}).Where("id = ?", id).Updates(user).Error
}
