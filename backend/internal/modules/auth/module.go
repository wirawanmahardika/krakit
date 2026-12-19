package auth

import (
	"krakit-backend/internal/platform/token"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Module struct {
	Handler *Handler
}

func NewModule(db *gorm.DB, tokens *token.Manager, cfg Config) *Module {
	repo := NewRepository(db)
	svc := NewService(repo, tokens, cfg)
	handler := NewHandler(svc, CookieConfig{
		Secure:   cfg.CookieSecure,
		SameSite: cfg.CookieSameSite,
		MaxAge:   tokens.RefreshTTL(),
	})

	return &Module{Handler: handler}
}

func (m *Module) RegisterRoutes(public fiber.Router) {
	public.Post("/login", m.Handler.Login)
	public.Post("/auth/refresh", m.Handler.Refresh)
	public.Post("/auth/logout", m.Handler.Logout)
}
