package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPAddr    string
	BaseURL     string
	DatabaseURL string
	RedisAddr   string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
		BaseURL:     getenv("BASE_URL", "http://localhost:8080"),
		DatabaseURL: getenv("DATABASE_URL", "postgres://urlshort:urlshort@localhost:5432/urlshort?sslmode=disable"),
		RedisAddr:   getenv("REDIS_ADDR", "localhost:6379"),
	}
	if cfg.BaseURL == "" {
		return cfg, fmt.Errorf("BASE_URL is required")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
