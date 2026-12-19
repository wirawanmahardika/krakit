package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"krakit-backend/internal/platform/storage"
	"krakit-backend/internal/platform/token"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	ServerAddr     string
	DBURL          string
	AdminUser      string
	AdminPassword  string
	JWTSecret      string
	JWTIssuer      string
	JWTAudience    string
	JWTAccessTTL   time.Duration
	JWTRefreshTTL  time.Duration
	CookieSecure       bool
	CookieSameSite     string
	AWSBucket          string
	AWSRegion          string
	AWSAccessKeyID     string
	AWSSecretAccessKey string
	AWSSessionToken    string
	AWSEndpoint        string
	AWSPublicEndpoint  string
	AWSUsePathStyle    bool
	CORSOrigins        []string
}

func Load() *AppConfig {
	_ = godotenv.Load()

	serverAddr := getEnv("SERVER_ADDR", "localhost:3000")
	dbURL := getEnv("DB_URL", "postgres://postgres:postgres@localhost:5432/krakit?sslmode=disable")
	corsRaw := getEnv("CORS_ORIGINS", "http://localhost:4000,http://localhost:4001")

	var origins []string
	for _, origin := range strings.Split(corsRaw, ",") {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return &AppConfig{
		ServerAddr:     serverAddr,
		DBURL:          dbURL,
		AdminUser:      os.Getenv("ADMIN"),
		AdminPassword:  os.Getenv("ADMIN_PASSWORD"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTIssuer:      getEnv("JWT_ISSUER", "krakit-api"),
		JWTAudience:    getEnv("JWT_AUDIENCE", "krakit-client"),
		JWTAccessTTL:   getDurationEnv("JWT_ACCESS_TTL", 15*time.Minute),
		JWTRefreshTTL:  getDurationEnv("JWT_REFRESH_TTL", 7*24*time.Hour),
		CookieSecure:       getBoolEnv("COOKIE_SECURE", false),
		CookieSameSite:     getEnv("COOKIE_SAME_SITE", "Lax"),
		AWSBucket:          os.Getenv("AWS_BUCKET"),
		AWSRegion:          getEnv("AWS_REGION", storage.DefaultRegion),
		AWSAccessKeyID:     os.Getenv("AWS_ACCESS_KEY_ID"),
		AWSSecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
		AWSSessionToken:    os.Getenv("AWS_SESSION_TOKEN"),
		AWSEndpoint:        os.Getenv("AWS_ENDPOINT"),
		AWSPublicEndpoint:  os.Getenv("AWS_PUBLIC_ENDPOINT"),
		AWSUsePathStyle:    getBoolEnv("AWS_USE_PATH_STYLE", false),
		CORSOrigins:        origins,
	}
}

// ValidateForAPI enforces security-critical configuration before starting the HTTP server.
func (c *AppConfig) ValidateForAPI() error {
	if len(c.JWTSecret) < token.MinSecretBytes {
		return fmt.Errorf(
			"JWT_SECRET must be set and at least %d bytes long (generate one with: openssl rand -base64 32)",
			token.MinSecretBytes,
		)
	}
	if strings.TrimSpace(c.JWTIssuer) == "" {
		return errors.New("JWT_ISSUER must not be empty")
	}
	if strings.TrimSpace(c.JWTAudience) == "" {
		return errors.New("JWT_AUDIENCE must not be empty")
	}
	if c.JWTAccessTTL <= 0 {
		return errors.New("JWT_ACCESS_TTL must be a positive duration (e.g. 15m)")
	}
	if c.JWTRefreshTTL <= 0 {
		return errors.New("JWT_REFRESH_TTL must be a positive duration (e.g. 168h)")
	}
	if c.JWTRefreshTTL <= c.JWTAccessTTL {
		return errors.New("JWT_REFRESH_TTL must be greater than JWT_ACCESS_TTL")
	}

	switch strings.ToLower(c.CookieSameSite) {
	case "lax", "strict":
	case "none":
		if !c.CookieSecure {
			return errors.New("COOKIE_SECURE must be true when COOKIE_SAME_SITE=None")
		}
	default:
		return fmt.Errorf("invalid COOKIE_SAME_SITE %q: must be Lax, Strict, or None", c.CookieSameSite)
	}

	if err := c.StorageConfig().ValidateCredentialsAndEndpoints(); err != nil {
		return err
	}

	return nil
}

func (c *AppConfig) StorageConfig() storage.Config {
	return storage.Config{
		Bucket:          c.AWSBucket,
		Region:          c.AWSRegion,
		AccessKeyID:     c.AWSAccessKeyID,
		SecretAccessKey: c.AWSSecretAccessKey,
		SessionToken:    c.AWSSessionToken,
		Endpoint:        c.AWSEndpoint,
		PublicEndpoint:  c.AWSPublicEndpoint,
		UsePathStyle:    c.AWSUsePathStyle,
	}
}

func (c *AppConfig) TokenConfig() token.Config {
	return token.Config{
		Secret:     c.JWTSecret,
		Issuer:     c.JWTIssuer,
		Audience:   c.JWTAudience,
		AccessTTL:  c.JWTAccessTTL,
		RefreshTTL: c.JWTRefreshTTL,
		Leeway:     token.DefaultLeeway,
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0
	}
	return d
}

func getBoolEnv(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return b
}
