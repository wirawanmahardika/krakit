package tutorial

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
	authenticated.Get("/tutorials", m.Handler.GetMany)
	authenticated.Get("/tutorial/:id", m.Handler.GetOne)

	admin.Post("/tutorial", m.Handler.CreateOne)
	admin.Get("/tutorials", m.Handler.AdminGetMany)
	admin.Delete("/tutorial/:id_tutorial", m.Handler.Delete)
	admin.Patch("/tutorial/update/:id", m.Handler.Update)
}
