package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration loaded from environment.
type Config struct {
	Env        string
	TenantMode string
	TenantID   string
	LogLevel   string

	PostgresHost     string
	PostgresPort     int
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string

	TimescaleHost string
	TimescalePort int

	RedisHost string
	RedisPort int

	GatewayJTT808Port    int
	GatewayJTT1078Port   int
	GatewayTeltonikaPort int

	APIHTTPPort int
	JWTSecret   string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Env:        envStr("OPENFMS_ENV", "development"),
		TenantMode: envStr("OPENFMS_TENANT_MODE", "single"),
		TenantID:   envStr("OPENFMS_TENANT_ID", "default"),
		LogLevel:   envStr("OPENFMS_LOG_LEVEL", "info"),

		PostgresHost:     envStr("POSTGRES_HOST", "localhost"),
		PostgresPort:     envInt("POSTGRES_PORT", 5432),
		PostgresDB:       envStr("POSTGRES_DB", "openfms"),
		PostgresUser:     envStr("POSTGRES_USER", "openfms"),
		PostgresPassword: envStr("POSTGRES_PASSWORD", "changeme"),

		TimescaleHost: envStr("TIMESCALE_HOST", "localhost"),
		TimescalePort: envInt("TIMESCALE_PORT", 5433),

		RedisHost: envStr("REDIS_HOST", "localhost"),
		RedisPort: envInt("REDIS_PORT", 6379),

		GatewayJTT808Port:    envInt("GATEWAY_JTT808_PORT", 7611),
		GatewayJTT1078Port:   envInt("GATEWAY_JTT1078_PORT", 1078),
		GatewayTeltonikaPort: envInt("GATEWAY_TELTONIKA_PORT", 8201),

		APIHTTPPort: envInt("API_HTTP_PORT", 8080),
		JWTSecret:   envStr("JWT_SECRET", "changeme"),
	}
}

func (c *Config) ValidateBackend() error {
	if !isStrictEnv(c.Env) {
		return nil
	}

	var errs []error
	if isWeakSecret(c.JWTSecret) {
		errs = append(errs, errors.New("JWT_SECRET must be set to a strong non-default value in production"))
	}
	if isWeakSecret(c.PostgresPassword) {
		errs = append(errs, errors.New("POSTGRES_PASSWORD must be set to a strong non-default value in production"))
	}
	return errors.Join(errs...)
}

func isStrictEnv(env string) bool {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "production", "prod", "staging":
		return true
	default:
		return false
	}
}

func isWeakSecret(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 16 {
		return true
	}
	switch strings.ToLower(value) {
	case "changeme", "change-me", "password", "secret", "default":
		return true
	default:
		return false
	}
}

func envStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

// PostgresDSN returns the PostgreSQL connection string.
func (c *Config) PostgresDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.PostgresHost, c.PostgresPort, c.PostgresUser, c.PostgresPassword, c.PostgresDB)
}

// RedisAddr returns the Redis address string.
func (c *Config) RedisAddr() string {
	return fmt.Sprintf("%s:%d", c.RedisHost, c.RedisPort)
}
