package overview

import (
	"krakit-backend/internal/server/middleware"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetLearningOverview(c fiber.Ctx) error {
	profile := UserProfile{
		ID:       middleware.UserID(c),
		Username: middleware.Username(c),
		Role:     middleware.Role(c),
	}

	data, err := h.service.GetLearningOverview(c.Context(), profile)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil ringkasan belajar",
		"data":    data,
	})
}

func (h *Handler) GetAdminDashboard(c fiber.Ctx) error {
	data, err := h.service.GetAdminDashboard()
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Berhasil mengambil ringkasan dashboard admin",
		"data":    data,
	})
}
