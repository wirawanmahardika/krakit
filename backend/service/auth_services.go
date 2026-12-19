package service

import (
	"errors"
	"krakit-backend/helper"
	"krakit-backend/model"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

type AuthService interface {
	Login(user *model.User) (string, string, error)
}

func NewAuthService(db *gorm.DB) AuthService {
	return &AuthServiceImpl{db: db}
}

type AuthServiceImpl struct {
	db *gorm.DB
}

func (service *AuthServiceImpl) Login(user *model.User) (string, string, error) {
	err := godotenv.Load()
	if err != nil {
		return "", "", err
	}

	if user.Username == os.Getenv("ADMIN") && user.Password == os.Getenv("ADMIN_PASSWORD") {
		return helper.CreateJwtToken(user, "admin")
	}

	userFromDb := new(model.User)
	if err = service.db.First(userFromDb, "username = ?", user.Username).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", fiber.NewError(401, "akun anda tidak terdaftar")
		}
		return "", "", err
	}

	if userFromDb.Username == user.Username && userFromDb.Password == user.Password {
		return helper.CreateJwtToken(userFromDb, "client")
	} else {
		return "", "", fiber.NewError(401, "password salah")
	}
}
