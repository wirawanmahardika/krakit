package tutorialtambahan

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
	authenticated.Get("/tutorial/:id_tutorial/tutorial-tambahans", m.Handler.GetMany)

	admin.Post("/tutorial-tambahan", m.Handler.CreateOne)
	admin.Get("/tutorial-tambahans", m.Handler.AdminGetMany)
	admin.Get("/tutorial-tambahan/:id", m.Handler.AdminGetOne)
	admin.Delete("/tutorial-tambahan/:id", m.Handler.Delete)
	admin.Patch("/tutorial-tambahan/update/:id", m.Handler.Update)
}
