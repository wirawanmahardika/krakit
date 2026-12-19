package config

import "github.com/gofiber/fiber/v3/middleware/cors"

func NewCorsConfig(origins []string) cors.Config {
	return cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{"GET", "DELETE", "POST", "PATCH"},
		AllowCredentials: true,
		AllowHeaders:     []string{"Accept", "Accept-Language", "Content-Language", "Content-Type", "Authorization"},
		MaxAge:           3600 * 3,
	}
}
