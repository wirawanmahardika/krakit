package middleware

import (
	"krakit-backend/internal/platform/token"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
)

func JwtAuth(tokens *token.Manager) fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{
			JWTAlg: jwtware.HS256,
			Key:    tokens.SigningSecret(),
		},
		Claims:        &token.Claims{},
		ParserOptions: tokens.ParserOptions(),
		SuccessHandler: func(c fiber.Ctx) error {
			claims := Claims(c)
			if claims == nil ||
				claims.TokenType != token.TokenTypeAccess ||
				claims.ID == "" ||
				claims.Subject == "" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "Unauthorized",
				})
			}
			return c.Next()
		},
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		},
	})
}

func AuthAdmin(c fiber.Ctx) error {
	if Role(c) != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Forbidden",
		})
	}

	return c.Next()
}

func Claims(c fiber.Ctx) *token.Claims {
	t := jwtware.FromContext(c)
	if t == nil {
		return nil
	}
	claims, ok := t.Claims.(*token.Claims)
	if !ok {
		return nil
	}
	return claims
}

func Role(c fiber.Ctx) string {
	claims := Claims(c)
	if claims == nil {
		return ""
	}
	return claims.Role
}

func UserID(c fiber.Ctx) uint {
	claims := Claims(c)
	if claims == nil {
		return 0
	}
	return claims.UserID
}

func Username(c fiber.Ctx) string {
	claims := Claims(c)
	if claims == nil {
		return ""
	}
	return claims.Username
}
