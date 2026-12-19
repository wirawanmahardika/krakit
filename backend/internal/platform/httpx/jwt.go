package httpx

import (
	"time"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func CreateJwtToken(id uint, username, role, secret string) (string, string, error) {
	claims := jwt.MapClaims{
		"id":       id,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(time.Hour * 3).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	return signed, role, err
}

func GetJwtClaims(c fiber.Ctx) jwt.MapClaims {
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

func GetRole(c fiber.Ctx) string {
	claims := GetJwtClaims(c)
	role, _ := claims["role"].(string)
	return role
}

func GetUserID(c fiber.Ctx) uint {
	claims := GetJwtClaims(c)
	id, _ := claims["id"].(float64)
	return uint(id)
}
