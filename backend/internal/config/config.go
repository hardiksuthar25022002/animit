package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"animit/backend/internal/mail"
)

// Config holds every runtime setting the API needs.
type Config struct {
	Env            string
	Addr           string
	DatabaseURL    string
	JWTSecret      []byte
	TokenTTL       time.Duration
	CookieName     string
	CookieSecure   bool
	AllowedOrigins []string
	AppURL         string

	AdminEmail    string
	AdminPassword string
	AdminName     string

	SMTP mail.Config
}

// Load reads configuration from the environment. A local .env file is loaded
// when present, but real environment variables always win.
func Load() (Config, error) {
	// Support running from backend/ or from the repository root.
	for _, path := range []string{".env", "../.env"} {
		if _, err := os.Stat(path); err == nil {
			_ = godotenv.Load(path)
			break
		}
	}

	env := getEnv("APP_ENV", "development")
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		if env == "production" {
			return Config{}, errors.New("JWT_SECRET must be set in production")
		}
		secret = "dev-only-insecure-secret-change-me"
	}

	ttl, err := time.ParseDuration(getEnv("TOKEN_TTL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid TOKEN_TTL: %w", err)
	}

	secure, err := strconv.ParseBool(getEnv("COOKIE_SECURE", strconv.FormatBool(env == "production")))
	if err != nil {
		return Config{}, fmt.Errorf("invalid COOKIE_SECURE: %w", err)
	}

	smtpPort, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid SMTP_PORT: %w", err)
	}

	cfg := Config{
		Env:            env,
		Addr:           getEnv("API_ADDR", ":8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://animit:animit@localhost:5432/animit?sslmode=disable"),
		JWTSecret:      []byte(secret),
		TokenTTL:       ttl,
		CookieName:     getEnv("COOKIE_NAME", "animit_session"),
		CookieSecure:   secure,
		AllowedOrigins: splitCSV(getEnv("ALLOWED_ORIGINS", "http://localhost:3000")),
		AppURL:         strings.TrimRight(getEnv("APP_URL", "http://localhost:3000"), "/"),
		AdminEmail:     strings.ToLower(getEnv("ADMIN_EMAIL", "admin@animit.dev")),
		AdminPassword:  getEnv("ADMIN_PASSWORD", "admin12345"),
		AdminName:      getEnv("ADMIN_NAME", "Animit Admin"),
		SMTP: mail.Config{
			Host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
			Port:     smtpPort,
			Username: os.Getenv("SMTP_USERNAME"),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     getEnv("SMTP_FROM", ""),
			FromName: getEnv("SMTP_FROM_NAME", "Animit"),
			TLS:      getEnv("SMTP_TLS", "starttls"),
		},
	}

	if cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		return Config{}, errors.New("ADMIN_EMAIL and ADMIN_PASSWORD must not be empty")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
