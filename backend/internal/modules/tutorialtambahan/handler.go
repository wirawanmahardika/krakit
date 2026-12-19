package tutorialtambahan

import (
	"krakit-backend/internal/platform/httpx"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateOne(c fiber.Ctx) error {
	item := new(TutorialTambahan)
	if err := c.Bind().Body(item); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak valid")
	}

	if err := h.service.CreateOne(item); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).SendString("Berhasil menambah sumber tutorial tambahan")
}

func (h *Handler) GetMany(c fiber.Ctx) error {
	idTutorial, err := httpx.ParamInt(c, "id_tutorial")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "parameter url tidak valid")
	}

	items, err := h.service.GetMany(idTutorial)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial tambahan",
		"data":    items,
	})
}

func (h *Handler) AdminGetOne(c fiber.Ctx) error {
	id, err := httpx.ParamInt(c, "id")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "parameter url tidak valid")
	}

	item, err := h.service.AdminGetOne(id)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data tutorial tambahan",
		"data":    item,
	})
}

func (h *Handler) AdminGetMany(c fiber.Ctx) error {
	items, err := h.service.AdminGetMany()
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial tambahan",
		"data":    items,
	})
}

func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := httpx.ParamInt(c, "id")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "parameter url tidak valid")
	}

	if err := h.service.Delete(id); err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus tutorial tambahan")
}

func (h *Handler) Update(c fiber.Ctx) error {
	id, err := httpx.ParamInt(c, "id")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "parameter url tidak valid")
	}

	reqBody := map[string]any{
		"name": "",
		"link": "",
	}

	if err := c.Bind().Body(&reqBody); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Request body tidak valid")
	}

	if err := h.service.Update(uint(id), reqBody); err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate tutorial tambahan")
}
