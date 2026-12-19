package token

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func Sign(id uint, username, role, secret string) (string, string, error) {
	claims := jwt.MapClaims{
		"id":       id,
		"username": username,
		"role":     role,
		"exp":      time.Now().Add(time.Hour * 3).Unix(),
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString([]byte(secret))
	return signed, role, err
}
