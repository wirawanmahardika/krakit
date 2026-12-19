package overview

import (
	"krakit-backend/internal/platform/storage"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Module struct {
	Handler *Handler
}

func NewModule(db *gorm.DB, blobStorage storage.BlobStorage) *Module {
	repo := NewRepository(db)
	svc := NewService(repo, blobStorage)
	handler := NewHandler(svc)

	return &Module{Handler: handler}
}

func (m *Module) RegisterRoutes(authenticated fiber.Router, admin fiber.Router) {
	authenticated.Get("/learning/overview", m.Handler.GetLearningOverview)
	admin.Get("/dashboard", m.Handler.GetAdminDashboard)
}
