package step

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Module struct {
	Handler *Handler
}

func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	return &Module{Handler: handler}
}

func (m *Module) RegisterRoutes(authenticated fiber.Router, admin fiber.Router) {
	authenticated.Get("/steps", m.Handler.GetMany)
	authenticated.Get("/step/:id", m.Handler.GetOne)

	admin.Post("/step", m.Handler.CreateOne)
	admin.Get("/steps", m.Handler.AdminGetMany)
	admin.Delete("/step/:id_step", m.Handler.Delete)
	admin.Patch("/step/update/:id", m.Handler.Update)
}
