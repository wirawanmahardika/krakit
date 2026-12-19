package auth

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Module struct {
	Handler *Handler
}

func NewModule(db *gorm.DB, cfg Config) *Module {
	repo := NewRepository(db)
	svc := NewService(repo, cfg)
	handler := NewHandler(svc)

	return &Module{Handler: handler}
}

func (m *Module) RegisterRoutes(public fiber.Router) {
	public.Post("/login", m.Handler.Login)
}
