package controller

import (
	"krakit-backend/helper"
	"krakit-backend/model"
	"krakit-backend/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type TutorialController interface {
	CreateOne(c *fiber.Ctx) error
	GetOne(c *fiber.Ctx) error
	GetMany(c *fiber.Ctx) error
	AdminGetMany(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
	Update(c *fiber.Ctx) error
}

func NewTutorialController(service service.TutorialService) TutorialController {
	return &TutorialControllerImpl{service: service}
}

type TutorialControllerImpl struct {
	service service.TutorialService
}

func (controller *TutorialControllerImpl) CreateOne(c *fiber.Ctx) error {
	tutorial := new(model.Tutorial)

	if err := c.BodyParser(tutorial); err != nil {
		return fiber.NewError(400, "body pada permintaan tidak valid")
	}

	idStep := c.FormValue("id_step")
	idStepInt64, err := strconv.Atoi(idStep)
	if err != nil {
		return fiber.NewError(400, "body pada permintaan tidak valid")
	}

	tutorial.IdStep = uint(idStepInt64)
	thumbnail, err := helper.FileToBinary(c, "thumbnail")
	if err != nil {
		return err
	}
	video, err := helper.FileToBinary(c, "video")
	if err != nil {
		return err
	}

	err = controller.service.CreateOne(tutorial, thumbnail, video)
	if err != nil {
		return err
	}

	return c.Status(201).SendString("Berhasil menambah tutorial")
}

func (controller *TutorialControllerImpl) GetOne(c *fiber.Ctx) error {
	idTutorial, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(404, "parameter tidak valid")
	}

	idUser := helper.GetId(c)
	userRole := helper.GetRole(c)
	tutorial, err := controller.service.GetOne(idUser, idTutorial, userRole)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data tutorial dengan id " + strconv.Itoa(idTutorial),
		"data":    tutorial,
	})
}

func (controller *TutorialControllerImpl) GetMany(c *fiber.Ctx) error {
	idStep := c.QueryInt("id_step", -1)
	idUser := helper.GetId(c)

	tutorials, err := controller.service.GetMany(idUser, idStep)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial",
		"data":    tutorials,
	})
}

func (controller *TutorialControllerImpl) AdminGetMany(c *fiber.Ctx) error {
	tutorials, err := controller.service.AdminGetMany()
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial",
		"data":    tutorials,
	})
}

func (controller *TutorialControllerImpl) Delete(c *fiber.Ctx) error {
	idTutorial, err := c.ParamsInt("id_tutorial")
	if err != nil {
		return fiber.NewError(400, "Parameter pada url tidak valid")
	}

	err = controller.service.Delete(idTutorial)
	if err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus tutorial")
}

func (controller *TutorialControllerImpl) Update(c *fiber.Ctx) error {
	idTutorial, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(400, "Parameter pada url tidak valid")
	}

	var tutorial = new(model.Tutorial)
	if err := c.BodyParser(tutorial); err != nil {
		return fiber.NewError(400, "request body tidak valid")
	}

	thumbnail, err := helper.FileToBinary(c, "thumbnail")
	if err != nil && err.Error() != "Gagal mengambil file" {
		return err
	}
	video, err := helper.FileToBinary(c, "video")
	if err != nil && err.Error() != "Gagal mengambil file" {
		return err
	}

	err = controller.service.Update(idTutorial, tutorial, thumbnail, video)
	if err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate tutorial")
}
