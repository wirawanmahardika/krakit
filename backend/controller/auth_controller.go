package controller

import (
	"krakit-backend/model"
	"krakit-backend/service"

	"github.com/gofiber/fiber/v2"
)

type AuthController interface {
	Login(c *fiber.Ctx) error
}

func NewAuthController(service service.AuthService) AuthController {
	return &AuthControllerImpl{service: service}
}

type AuthControllerImpl struct {
	service service.AuthService
}

func (controller *AuthControllerImpl) Login(c *fiber.Ctx) error {
	user := new(model.User)
	if err := c.BodyParser(user); err != nil {
		return fiber.NewError(400, "body pada permintaan tidak dapat diparsing")
	}

	token, role, err := controller.service.Login(user)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil login",
		"token":   token,
		"role":    role,
	})
}
