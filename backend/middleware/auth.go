package middleware

import (
	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

var JwtAuth = jwtware.New(jwtware.Config{
	SigningKey: jwtware.SigningKey{Key: []byte("secret")},
	ErrorHandler: func(c *fiber.Ctx, err error) error {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	},
})

func AuthAdmin(c *fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	role := claims["role"].(string)
	println(role)
	if role != "admin" {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	return c.Next()
}
