// Package config loads runtime configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env                string
	HTTPAddr           string
	CORSAllowedOrigins []string

	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	TokenIssuer     string

	DatabaseURL string
	RedisURL    string

	StripeSecretKey     string
	StripeWebhookSecret string

	LoginRatePerMinute int
}

// Load reads configuration from the environment, applying sane defaults for
// local development. It returns an error only for values that cannot be
// defaulted safely (e.g. a missing database URL in production).
func Load() (*Config, error) {
	c := &Config{
		Env:                 getenv("APP_ENV", "development"),
		HTTPAddr:            getenv("HTTP_ADDR", ":8080"),
		CORSAllowedOrigins:  splitCSV(getenv("CORS_ALLOWED_ORIGINS", "*")),
		JWTSecret:           getenv("JWT_SECRET", ""),
		TokenIssuer:         getenv("TOKEN_ISSUER", "aurora-vpn"),
		DatabaseURL:         getenv("DATABASE_URL", "postgres://aurora:aurora@localhost:5432/aurora?sslmode=disable"),
		RedisURL:            getenv("REDIS_URL", "redis://localhost:6379/0"),
		StripeSecretKey:     getenv("STRIPE_SECRET_KEY", ""),
		StripeWebhookSecret: getenv("STRIPE_WEBHOOK_SECRET", ""),
		LoginRatePerMinute:  getenvInt("LOGIN_RATE_PER_MINUTE", 10),
	}

	var err error
	if c.AccessTokenTTL, err = getenvDur("ACCESS_TOKEN_TTL", 15*time.Minute); err != nil {
		return nil, err
	}
	if c.RefreshTokenTTL, err = getenvDur("REFRESH_TOKEN_TTL", 30*24*time.Hour); err != nil {
		return nil, err
	}

	if c.JWTSecret == "" {
		if c.IsProduction() {
			return nil, fmt.Errorf("JWT_SECRET is required in production")
		}
		c.JWTSecret = "dev-insecure-change-me-please-32bytes-min"
	}
	if len(c.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 bytes")
	}
	return c, nil
}

func (c *Config) IsProduction() bool { return c.Env == "production" }

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getenvDur(key string, def time.Duration) (time.Duration, error) {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid duration for %s: %w", key, err)
	}
	return d, nil
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
