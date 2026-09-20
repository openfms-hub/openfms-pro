package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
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

	GatewayJTT808Port               int
	GatewayJTT1078Port              int
	GatewayTeltonikaPort            int
	GatewayJTT808RegistrationMode   string
	GatewayJTT808CredentialTTL      time.Duration
	GatewayJTT808CredentialCapacity int
	GatewayHandshakeTimeout         time.Duration

	gatewayJTT808CredentialCapacityErr error

	APIHTTPPort int
	JWTSecret   string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	credentialCapacity, credentialCapacityErr := envIntStrict("GATEWAY_JTT808_CREDENTIAL_CAPACITY", 10000)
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

		GatewayJTT808Port:               envInt("GATEWAY_JTT808_PORT", 7611),
		GatewayJTT1078Port:              envInt("GATEWAY_JTT1078_PORT", 1078),
		GatewayTeltonikaPort:            envInt("GATEWAY_TELTONIKA_PORT", 8201),
		GatewayJTT808RegistrationMode:   strings.ToLower(strings.TrimSpace(envStr("GATEWAY_JTT808_REGISTRATION_MODE", "disabled"))),
		GatewayJTT808CredentialTTL:      envDuration("GATEWAY_JTT808_CREDENTIAL_TTL", 720*time.Hour),
		GatewayJTT808CredentialCapacity: credentialCapacity,
		GatewayHandshakeTimeout:         envDuration("GATEWAY_HANDSHAKE_TIMEOUT", 5*time.Second),

		gatewayJTT808CredentialCapacityErr: credentialCapacityErr,

		APIHTTPPort: envInt("API_HTTP_PORT", 8080),
		JWTSecret:   envStr("JWT_SECRET", "changeme"),
	}
}

func (c *Config) ValidateGateway() error {
	var errs []error
	if c.gatewayJTT808CredentialCapacityErr != nil {
		errs = append(errs, c.gatewayJTT808CredentialCapacityErr)
	}
	if c.GatewayJTT808RegistrationMode != "disabled" && c.GatewayJTT808RegistrationMode != "open" {
		errs = append(errs, errors.New("GATEWAY_JTT808_REGISTRATION_MODE must be disabled or open"))
	}
	if isStrictEnv(c.Env) && c.GatewayJTT808RegistrationMode == "open" {
		errs = append(errs, errors.New("GATEWAY_JTT808_REGISTRATION_MODE=open is forbidden in production, prod, and staging"))
	}
	if c.GatewayJTT808CredentialTTL < time.Hour || c.GatewayJTT808CredentialTTL > 2160*time.Hour {
		errs = append(errs, errors.New("GATEWAY_JTT808_CREDENTIAL_TTL must be between 1h and 2160h"))
	}
	if c.GatewayJTT808CredentialCapacity < 1 || c.GatewayJTT808CredentialCapacity > 1000000 {
		errs = append(errs, errors.New("GATEWAY_JTT808_CREDENTIAL_CAPACITY must be between 1 and 1000000"))
	}
	if c.GatewayHandshakeTimeout < time.Second || c.GatewayHandshakeTimeout > 30*time.Second {
		errs = append(errs, errors.New("GATEWAY_HANDSHAKE_TIMEOUT must be between 1s and 30s"))
	}
	return errors.Join(errs...)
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

func envIntStrict(key string, fallback int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return parsed, nil
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil {
			return 0
		}
		return duration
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
