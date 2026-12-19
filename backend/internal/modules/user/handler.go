package user

import (
	"krakit-backend/internal/server/request"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateUser(c fiber.Ctx) error {
	req := new(CreateUserRequest)
	if err := c.Bind().Body(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak dapat diparsing")
	}

	if err := h.service.CreateUser(req); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).SendString("Berhasil menambah user")
}

func (h *Handler) GetOne(c fiber.Ctx) error {
	id, err := request.ParamInt(c, "id")
	if err != nil || id <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "parameter pada url tidak valid")
	}

	u, err := h.service.GetOne(id)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data user",
		"data":    u,
	})
}

func (h *Handler) GetMany(c fiber.Ctx) error {
	users, err := h.service.GetMany()
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil data users",
		"data":    users,
	})
}

func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := request.ParamInt(c, "id")
	if err != nil || id <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "parameter pada url tidak valid")
	}

	if err := h.service.Delete(id); err != nil {
		return err
	}

	return c.SendString("Berhasil menghapus user")
}

func (h *Handler) Update(c fiber.Ctx) error {
	id, err := request.ParamInt(c, "id")
	if err != nil || id <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "parameter pada url tidak valid")
	}

	req := new(UpdateUserRequest)
	if err := c.Bind().Body(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "request body tidak valid")
	}

	if err := h.service.Update(id, req); err != nil {
		return err
	}

	return c.SendString("Berhasil mengupdate user")
}
