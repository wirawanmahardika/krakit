package server

import (
	"errors"
	"fmt"
	"log"
	"time"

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
	"krakit-backend/internal/server/request"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"gorm.io/gorm"
)

func New(cfg *config.AppConfig, db *gorm.DB, blobStorage storage.BlobStorage) (*fiber.App, error) {
	tokenManager, err := token.NewManager(cfg.TokenConfig())
	if err != nil {
		return nil, fmt.Errorf("initialize token manager: %w", err)
	}

	app := fiber.New(fiber.Config{
		BodyLimit:    int(request.MaxVideoBytes + request.MaxThumbnailBytes + (5 << 20)),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 2 * time.Minute,
		IdleTimeout:  60 * time.Second,
		ErrorHandler: errorHandler,
	})

	hstsMaxAge := 0
	if cfg.CookieSecure {
		hstsMaxAge = 31536000
	}
	app.Use(helmet.New(helmet.Config{
		XFrameOptions:             "DENY",
		CrossOriginResourcePolicy: "cross-origin",
		HSTSMaxAge:                hstsMaxAge,
	}))

	app.Use(compress.New(compress.Config{
		Level: compress.LevelDefault,
	}))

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
		AllowedOrigins: cfg.CORSOrigins,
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
	if database.IsUniqueViolation(err) {
		return c.Status(fiber.StatusConflict).SendString("Data sudah ada atau duplikat")
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).SendString(fiberErr.Message)
	}

	log.Printf("unhandled error on %s %s: %v", c.Method(), c.Path(), err)
	return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
}
