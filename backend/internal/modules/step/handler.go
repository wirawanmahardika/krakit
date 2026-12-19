package step

import (
	"krakit-backend/internal/platform/httpx"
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
	s := new(Step)
	if err := c.Bind().Body(s); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak valid")
	}

	if err := h.service.CreateOne(s); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).SendString("Berhasil menambah step")
}

func (h *Handler) GetOne(c fiber.Ctx) error {
	idStep, err := httpx.ParamInt(c, "id")
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "parameter tidak valid")
	}

	idUser := httpx.GetUserID(c)
	userRole := httpx.GetRole(c)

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
	idUser := httpx.GetUserID(c)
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
	idStep, err := httpx.ParamInt(c, "id_step")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "parameters pada url tidak valid")
	}

	if err := h.service.Delete(idStep); err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus step")
}

func (h *Handler) Update(c fiber.Ctx) error {
	id, err := httpx.ParamInt(c, "id")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "parameters pada url tidak valid")
	}

	reqBody := map[string]any{
		"name":   "",
		"status": false,
	}

	if err := c.Bind().Body(&reqBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body request tidak valid")
	}

	if err := h.service.Update(uint(id), reqBody); err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate step")
}
