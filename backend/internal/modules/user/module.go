package user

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

func (m *Module) RegisterRoutes(admin fiber.Router) {
	admin.Post("/user", m.Handler.CreateUser)
	admin.Get("/users", m.Handler.GetMany)
	admin.Get("/user/:id", m.Handler.GetOne)
	admin.Delete("/user/:id", m.Handler.Delete)
	admin.Patch("/user/update/:id", m.Handler.Update)
}
