package step

import (
	"krakit-backend/internal/server/middleware"
	"krakit-backend/internal/server/request"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateOne(c fiber.Ctx) error {
	req := new(CreateStepRequest)
	if err := c.Bind().Body(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak valid")
	}

	if err := h.service.CreateOne(req); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).SendString("Berhasil menambah step")
}

func (h *Handler) GetOne(c fiber.Ctx) error {
	idStep, err := request.ParamInt(c, "id")
	if err != nil || idStep <= 0 {
		return fiber.NewError(fiber.StatusNotFound, "parameter tidak valid")
	}

	idUser := middleware.UserID(c)
	userRole := middleware.Role(c)

	s, err := h.service.GetOne(idUser, idStep, userRole)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data step dengan id " + strconv.Itoa(idStep),
		"data":    s,
	})
}

func (h *Handler) GetMany(c fiber.Ctx) error {
	idUser := middleware.UserID(c)
	steps, err := h.service.GetMany(idUser)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data steps",
		"data":    steps,
	})
}

func (h *Handler) AdminGetMany(c fiber.Ctx) error {
	join := fiber.Query[bool](c, "join", true)

	steps, err := h.service.AdminGetMany(join)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data steps dan usernya",
		"data":    steps,
	})
}

func (h *Handler) Delete(c fiber.Ctx) error {
	idStep, err := request.ParamInt(c, "id_step")
	if err != nil || idStep <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "parameters pada url tidak valid")
	}

	if err := h.service.Delete(idStep); err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus step")
}

func (h *Handler) Update(c fiber.Ctx) error {
	id, err := request.ParamInt(c, "id")
	if err != nil || id <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "parameters pada url tidak valid")
	}

	req := new(UpdateStepRequest)
	if err := c.Bind().Body(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body request tidak valid")
	}

	if err := h.service.Update(uint(id), req); err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate step")
}
