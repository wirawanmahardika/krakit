package controller

import (
	"fmt"
	"krakit-backend/helper"
	"krakit-backend/model"
	"krakit-backend/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type StepController interface {
	CreateOne(c *fiber.Ctx) error
	GetOne(c *fiber.Ctx) error
	GetMany(c *fiber.Ctx) error
	AdminGetMany(c *fiber.Ctx) error
	Delete(c *fiber.Ctx) error
	Update(c *fiber.Ctx) error
}

func NewStepController(service service.StepService) StepController {
	return &StepControllerImpl{service: service}
}

type StepControllerImpl struct {
	service service.StepService
}

func (controller *StepControllerImpl) CreateOne(c *fiber.Ctx) error {
	step := new(model.Step)
	if err := c.BodyParser(step); err != nil {
		fmt.Println(step.IdUser)
		return fiber.NewError(400, "body pada permintaan tidak valid")
	}

	err := controller.service.CreateOne(step)
	if err != nil {
		return err
	}

	return c.Status(201).SendString("Berhasil menambah step")
}

func (controller *StepControllerImpl) GetOne(c *fiber.Ctx) error {
	idStep, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(404, "parameter tidak valid")
	}

	idUser := helper.GetId(c)
	userRole := helper.GetRole(c)

	step, err := controller.service.GetOne(idUser, idStep, userRole)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data step dengan id " + strconv.Itoa(idStep),
		"data":    step,
	})
}

func (controller *StepControllerImpl) GetMany(c *fiber.Ctx) error {
	idUser := helper.GetId(c)
	steps, err := controller.service.GetMany(idUser)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data steps",
		"data":    steps,
	})
}

func (controller *StepControllerImpl) AdminGetMany(c *fiber.Ctx) error {
	join := c.QueryBool("join", true)

	steps, err := controller.service.AdminGetMany(join)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data steps dan usernya",
		"data":    steps,
	})
}

func (controller *StepControllerImpl) Delete(c *fiber.Ctx) error {
	id_step, err := c.ParamsInt("id_step")
	if err != nil {
		return fiber.NewError(400, "parameters pada url tidak valid")
	}

	err = controller.service.Delete(id_step)
	if err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus step")
}

func (controller *StepControllerImpl) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.NewError(400, "parameters pada url tidak valid")
	}

	reqBody := map[string]any{
		"name":   "",
		"status": false,
	}

	err = c.BodyParser(&reqBody)
	if err != nil {
		return fiber.NewError(400, "body request tidak valid")
	}

	err = controller.service.Update(uint(id), reqBody)
	if err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate step")
}
