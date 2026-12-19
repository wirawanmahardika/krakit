package auth

import (
	"net/url"
	"strings"
	"time"

	"krakit-backend/internal/platform/token"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"gorm.io/gorm"
)

type Module struct {
	Handler        *Handler
	allowedOrigins map[string]struct{}
}

func NewModule(db *gorm.DB, tokens *token.Manager, cfg Config) *Module {
	repo := NewRepository(db)
	svc := NewService(repo, tokens, cfg)
	handler := NewHandler(svc, CookieConfig{
		Secure:   cfg.CookieSecure,
		SameSite: cfg.CookieSameSite,
		MaxAge:   tokens.RefreshTTL(),
	})

	allowed := make(map[string]struct{}, len(cfg.AllowedOrigins))
	for _, origin := range cfg.AllowedOrigins {
		norm := normalizeOrigin(origin)
		if norm != "" {
			allowed[norm] = struct{}{}
		}
	}

	return &Module{
		Handler:        handler,
		allowedOrigins: allowed,
	}
}

func (m *Module) RegisterRoutes(public fiber.Router) {
	loginLimiter := limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Terlalu banyak percobaan login, silakan coba lagi nanti",
			})
		},
	})

	refreshLimiter := limiter.New(limiter.Config{
		Max:        30,
		Expiration: 1 * time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Terlalu banyak permintaan refresh token, silakan coba lagi nanti",
			})
		},
	})

	csrfOriginGuard := m.originGuard()

	public.Post("/login", loginLimiter, m.Handler.Login)
	public.Post("/auth/refresh", csrfOriginGuard, refreshLimiter, m.Handler.Refresh)
	public.Post("/auth/logout", csrfOriginGuard, m.Handler.Logout)
}

// originGuard mitigates cross-site CSRF on cookie-authenticated endpoints
// (/auth/refresh, /auth/logout) by validating browser Origin / Referer headers.
func (m *Module) originGuard() fiber.Handler {
	return func(c fiber.Ctx) error {
		if len(m.allowedOrigins) == 0 {
			return c.Next()
		}

		if origin := strings.TrimSpace(c.Get("Origin")); origin != "" {
			if _, ok := m.allowedOrigins[normalizeOrigin(origin)]; !ok {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error": "Origin tidak diizinkan",
				})
			}
			return c.Next()
		}

		if referer := strings.TrimSpace(c.Get("Referer")); referer != "" {
			parsed, err := url.Parse(referer)
			if err != nil || parsed.Scheme == "" || parsed.Host == "" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error": "Referer tidak valid",
				})
			}
			refOrigin := normalizeOrigin(parsed.Scheme + "://" + parsed.Host)
			if _, ok := m.allowedOrigins[refOrigin]; !ok {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error": "Referer tidak diizinkan",
				})
			}
		}

		return c.Next()
	}
}

func normalizeOrigin(raw string) string {
	return strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), "/")
}
