package tutorialtambahan

import (
	"krakit-backend/internal/server/middleware"
	"krakit-backend/internal/server/request"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateOne(c fiber.Ctx) error {
	req := new(CreateTutorialTambahanRequest)
	if err := c.Bind().Body(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak valid")
	}

	item := &TutorialTambahan{
		IdTutorial: req.IdTutorial,
		Name:       req.Name,
		Link:       req.Link,
	}
	if err := h.service.CreateOne(item); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).SendString("Berhasil menambah sumber tutorial tambahan")
}

func (h *Handler) GetMany(c fiber.Ctx) error {
	idTutorial, err := request.ParamInt(c, "id_tutorial")
	if err != nil || idTutorial <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "parameter url tidak valid")
	}

	userID := middleware.UserID(c)
	role := middleware.Role(c)

	items, err := h.service.GetMany(userID, idTutorial, role)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil banyak data tutorial tambahan",
		"data":    items,
	})
}

func (h *Handler) AdminGetOne(c fiber.Ctx) error {
	id, err := request.ParamInt(c, "id")
	if err != nil || id <= 0 {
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
	id, err := request.ParamInt(c, "id")
	if err != nil || id <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "parameter url tidak valid")
	}

	if err := h.service.Delete(id); err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus tutorial tambahan")
}

func (h *Handler) Update(c fiber.Ctx) error {
	id, err := request.ParamInt(c, "id")
	if err != nil || id <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "parameter url tidak valid")
	}

	req := new(UpdateTutorialTambahanRequest)
	if err := c.Bind().Body(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Request body tidak valid")
	}

	if err := h.service.Update(uint(id), req); err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate tutorial tambahan")
}
