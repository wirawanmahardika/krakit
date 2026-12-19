package config

import "github.com/gofiber/fiber/v2/middleware/cors"

var CorsConfig = cors.Config{
	AllowOrigins:     "http://localhost:4000,http://localhost:4001",
	AllowMethods:     "GET,DELETE,POST,PATCH",
	AllowCredentials: true,
	AllowHeaders:     "Accept, Accept-Language, Content-Language, Content-Type, Authorization",
	MaxAge:           3600 * 3,
}
