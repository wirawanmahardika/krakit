package auth

import "github.com/gofiber/fiber/v3"

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(c fiber.Ctx) error {
	req := new(LoginRequest)
	if err := c.Bind().Body(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak dapat diparsing")
	}

	token, role, err := h.service.Login(req)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil login",
		"token":   token,
		"role":    role,
	})
}
