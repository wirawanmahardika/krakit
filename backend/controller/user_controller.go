package controller

import (
	"krakit-backend/model"
	"krakit-backend/service"

	"github.com/gofiber/fiber/v2"
)

type UserController interface {
	CreateUser(c *fiber.Ctx) error
	GetOne(c *fiber.Ctx) error
	GetMany(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
	Update(c *fiber.Ctx) error
}

func NewUserController(service service.UserService) UserController {
	return &UserControllerImpl{service: service}
}

type UserControllerImpl struct {
	service service.UserService
}

func (controller *UserControllerImpl) CreateUser(c *fiber.Ctx) error {
	user := new(model.User)
	if err := c.BodyParser(user); err != nil {
		return fiber.NewError(400, "body pada permintaan tidak dapat diparsing")
	}

	if err := controller.service.CreateUser(user); err != nil {
		return err
	}

	return c.Status(201).SendString("Berhasil menambah user")
}

func (controller *UserControllerImpl) GetOne(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(400, "parameter pada url tidak valid")
	}

	user, err := controller.service.GetOne(id)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data user",
		"data":    user,
	})
}

func (controller *UserControllerImpl) GetMany(c *fiber.Ctx) error {
	users, err := controller.service.GetMany()
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data users",
		"data":    users,
	})
}

func (controller *UserControllerImpl) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(400, "parameter pada url tidak valid")
	}

	err = controller.service.Delete(id)
	if err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus user")
}

func (controller *UserControllerImpl) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(400, "parameter pada url tidak valid")
	}

	user := new(model.User)
	if err := c.BodyParser(user); err != nil {
		return fiber.NewError(400, "request body tidak valid")
	}

	err = controller.service.Update(id, user)
	if err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate user")
}
