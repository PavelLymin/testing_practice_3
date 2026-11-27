package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

type Config struct {
	DatabasePath string
	JWTSecret    []byte
	JWTTTL       time.Duration
	HTTPAddr     string
	Currency     string
}

func Load() (Config, error) {
	cfg := Config{
		DatabasePath: envOr("DATABASE_PATH", "./subscriptions.db"),
		JWTSecret:    []byte(os.Getenv("JWT_SECRET")),
		JWTTTL:       24 * time.Hour,
		HTTPAddr:     envOr("HTTP_ADDR", ":8080"),
		Currency:     strings.ToUpper(envOr("CURRENCY", "RUB")),
	}
	if value := strings.TrimSpace(os.Getenv("JWT_TTL")); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil || duration <= 0 {
			return Config{}, errors.New("JWT_TTL must be a positive duration, for example 24h")
		}
		cfg.JWTTTL = duration
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	if len(cfg.Currency) != 3 {
		return Config{}, errors.New("CURRENCY must be a three-letter currency code")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
