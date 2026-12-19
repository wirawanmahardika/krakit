package middleware

import (
	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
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
	if Role(c) != "admin" {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	return c.Next()
}

func Claims(c fiber.Ctx) jwt.MapClaims {
	token := jwtware.FromContext(c)
	if token == nil {
		return jwt.MapClaims{}
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return jwt.MapClaims{}
	}
	return claims
}

func Role(c fiber.Ctx) string {
	role, _ := Claims(c)["role"].(string)
	return role
}

func UserID(c fiber.Ctx) uint {
	id, _ := Claims(c)["id"].(float64)
	return uint(id)
}
