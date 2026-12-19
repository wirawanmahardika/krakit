package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	ServerAddr    string
	DBURL         string
	AdminUser     string
	AdminPassword string
	JWTSecret     string
	AWSBucket     string
	AWSEndpoint   string
	CORSOrigins   []string
}

func Load() *AppConfig {
	_ = godotenv.Load()

	serverAddr := getEnv("SERVER_ADDR", "localhost:3000")
	dbURL := getEnv("DB_URL", "postgres://postgres:postgres@localhost:5432/krakit?sslmode=disable")
	jwtSecret := getEnv("JWT_SECRET", "secret")
	corsRaw := getEnv("CORS_ORIGINS", "http://localhost:4000,http://localhost:4001")

	var origins []string
	for _, origin := range strings.Split(corsRaw, ",") {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return &AppConfig{
		ServerAddr:    serverAddr,
		DBURL:         dbURL,
		AdminUser:     os.Getenv("ADMIN"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		JWTSecret:     jwtSecret,
		AWSBucket:     os.Getenv("AWS_BUCKET"),
		AWSEndpoint:   os.Getenv("AWS_ENDPOINT"),
		CORSOrigins:   origins,
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
