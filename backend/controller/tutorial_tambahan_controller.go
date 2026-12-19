package controller

import (
	"krakit-backend/model"
	"krakit-backend/service"

	"github.com/gofiber/fiber/v2"
)

type TutorialTambahanController interface {
	CreateOne(c *fiber.Ctx) error
	GetMany(c *fiber.Ctx) error
	AdminGetOne(c *fiber.Ctx) error
	AdminGetMany(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
	Update(c *fiber.Ctx) error
}

func NewTutorialTambahanController(service service.TutorialTambahanService) TutorialTambahanController {
	return &TutorialTambahanControllerImpl{service: service}
}

type TutorialTambahanControllerImpl struct {
	service service.TutorialTambahanService
}

func (controller *TutorialTambahanControllerImpl) CreateOne(c *fiber.Ctx) error {
	tutorial := new(model.TutorialTambahan)

	if err := c.BodyParser(tutorial); err != nil {
		return fiber.NewError(400, "body pada permintaan tidak valid")
	}

	err := controller.service.CreateOne(tutorial)
	if err != nil {
		return err
	}

	return c.Status(201).SendString("Berhasil menambah sumber tutorial tambahan")
}

func (controller *TutorialTambahanControllerImpl) GetMany(c *fiber.Ctx) error {
	idTutorial, err := c.ParamsInt("id_tutorial", -1)
	if err != nil {
		return fiber.NewError(400, "parameter url tidak valid")
	}

	tutorials, err := controller.service.GetMany(idTutorial)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial tambahan",
		"data":    tutorials,
	})
}

func (controller *TutorialTambahanControllerImpl) AdminGetOne(c *fiber.Ctx) error {
	idTutorial, err := c.ParamsInt("id", -1)
	if err != nil {
		return fiber.NewError(400, "parameter url tidak valid")
	}
	println(idTutorial)

	tutorial, err := controller.service.AdminGetOne(idTutorial)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data tutorial tambahan",
		"data":    tutorial,
	})
}

func (controller *TutorialTambahanControllerImpl) AdminGetMany(c *fiber.Ctx) error {
	tutorials, err := controller.service.AdminGetMany()
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial tambahan",
		"data":    tutorials,
	})
}

func (controller *TutorialTambahanControllerImpl) Delete(c *fiber.Ctx) error {
	idTutorialTambahan, err := c.ParamsInt("id")
	if err != nil {
		return err
	}

	err = controller.service.Delete(idTutorialTambahan)
	if err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus tutorial tambahan")
}

func (controller *TutorialTambahanControllerImpl) Update(c *fiber.Ctx) error {
	idTutorialTambahan, err := c.ParamsInt("id")
	if err != nil {
		return err
	}

	reqBody := map[string]any{
		"name": "",
		"link": "",
	}

	if err = c.BodyParser(&reqBody); err != nil {
		return fiber.NewError(400, "Request body tidak valid")
	}

	err = controller.service.Update(uint(idTutorialTambahan), reqBody)
	if err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus tutorial tambahan")
}
