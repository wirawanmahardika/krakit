package middleware

import (
	"krakit-backend/internal/platform/httpx"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
)

func JwtAuth(secret string) fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(secret)},
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		},
	})
}

func AuthAdmin(c fiber.Ctx) error {
	if httpx.GetRole(c) != "admin" {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	return c.Next()
}
