package server

import (
	"errors"
	"fmt"
	"log"

	"krakit-backend/internal/config"
	"krakit-backend/internal/modules/auth"
	"krakit-backend/internal/modules/overview"
	"krakit-backend/internal/modules/step"
	"krakit-backend/internal/modules/tutorial"
	"krakit-backend/internal/modules/tutorialtambahan"
	"krakit-backend/internal/modules/user"
	"krakit-backend/internal/platform/database"
	"krakit-backend/internal/platform/storage"
	"krakit-backend/internal/platform/token"
	"krakit-backend/internal/server/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"gorm.io/gorm"
)

func New(cfg *config.AppConfig, db *gorm.DB, blobStorage storage.BlobStorage) (*fiber.App, error) {
	tokenManager, err := token.NewManager(cfg.TokenConfig())
	if err != nil {
		return nil, fmt.Errorf("initialize token manager: %w", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{"GET", "DELETE", "POST", "PATCH"},
		AllowCredentials: true,
		AllowHeaders:     []string{"Accept", "Accept-Language", "Content-Language", "Content-Type", "Authorization"},
		MaxAge:           3600 * 3,
	}))

	authModule := auth.NewModule(db, tokenManager, auth.Config{
		AdminUser:      cfg.AdminUser,
		AdminPassword:  cfg.AdminPassword,
		CookieSecure:   cfg.CookieSecure,
		CookieSameSite: cfg.CookieSameSite,
	})
	userModule := user.NewModule(db)
	stepModule := step.NewModule(db)
	tutorialModule := tutorial.NewModule(db, blobStorage)
	tutorialTambahanModule := tutorialtambahan.NewModule(db)
	overviewModule := overview.NewModule(db, blobStorage)

	// Public routes
	authModule.RegisterRoutes(app)

	// Authenticated routes
	authenticated := app.Group("", middleware.JwtAuth(tokenManager))

	// Admin routes (inherits JWT auth + requires admin role)
	admin := authenticated.Group("/admin", middleware.AuthAdmin)

	userModule.RegisterRoutes(admin)
	stepModule.RegisterRoutes(authenticated, admin)
	tutorialModule.RegisterRoutes(authenticated, admin)
	tutorialTambahanModule.RegisterRoutes(authenticated, admin)
	overviewModule.RegisterRoutes(authenticated, admin)

	return app, nil
}

func errorHandler(c fiber.Ctx, err error) error {
	if database.IsForeignKeyViolation(err) {
		return c.Status(fiber.StatusBadRequest).SendString("Data masih memiliki relasi, tidak bisa dihapus")
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).SendString(fiberErr.Message)
	}

	log.Printf("unhandled error on %s %s: %v", c.Method(), c.Path(), err)
	return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
}
