package app

import (
	"krakit-backend/internal/modules/auth"
	"krakit-backend/internal/modules/step"
	"krakit-backend/internal/modules/tutorial"
	"krakit-backend/internal/modules/tutorialtambahan"
	"krakit-backend/internal/modules/user"
	"krakit-backend/internal/platform/config"
	"krakit-backend/internal/platform/middleware"
	"krakit-backend/internal/platform/storage"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"gorm.io/gorm"
)

func New(cfg *config.AppConfig, db *gorm.DB, blobStorage storage.BlobStorage) *fiber.App {
	app := fiber.New(config.NewFiberConfig())
	app.Use(cors.New(config.NewCorsConfig(cfg.CORSOrigins)))

	authModule := auth.NewModule(db, auth.Config{
		AdminUser:     cfg.AdminUser,
		AdminPassword: cfg.AdminPassword,
		JWTSecret:     cfg.JWTSecret,
	})
	userModule := user.NewModule(db)
	stepModule := step.NewModule(db)
	tutorialModule := tutorial.NewModule(db, blobStorage)
	tutorialTambahanModule := tutorialtambahan.NewModule(db)

	// Public routes
	authModule.RegisterRoutes(app)

	// Authenticated routes
	authenticated := app.Group("", middleware.JwtAuth(cfg.JWTSecret))

	// Admin routes (inherits JWT auth + requires admin role)
	admin := authenticated.Group("/admin", middleware.AuthAdmin)

	userModule.RegisterRoutes(admin)
	stepModule.RegisterRoutes(authenticated, admin)
	tutorialModule.RegisterRoutes(authenticated, admin)
	tutorialTambahanModule.RegisterRoutes(authenticated, admin)

	return app
}
