package config

import (
	"strings"
	"testing"
)

func TestValidateBackendAllowsDevelopmentDefaults(t *testing.T) {
	cfg := &Config{
		Env:              "development",
		JWTSecret:        "changeme",
		PostgresPassword: "changeme",
	}

	if err := cfg.ValidateBackend(); err != nil {
		t.Fatalf("expected development defaults to be allowed, got %v", err)
	}
}

func TestValidateBackendRejectsProductionDefaults(t *testing.T) {
	cfg := &Config{
		Env:              "production",
		JWTSecret:        "changeme",
		PostgresPassword: "changeme",
	}

	err := cfg.ValidateBackend()
	if err == nil {
		t.Fatal("expected production defaults to be rejected")
	}
	msg := err.Error()
	if !strings.Contains(msg, "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET error, got %q", msg)
	}
	if !strings.Contains(msg, "POSTGRES_PASSWORD") {
		t.Fatalf("expected POSTGRES_PASSWORD error, got %q", msg)
	}
}

func TestValidateBackendAcceptsProductionStrongSecrets(t *testing.T) {
	cfg := &Config{
		Env:              "production",
		JWTSecret:        "prod-jwt-secret-at-least-16-chars",
		PostgresPassword: "prod-db-password-at-least-16-chars",
	}

	if err := cfg.ValidateBackend(); err != nil {
		t.Fatalf("expected strong production config to be valid, got %v", err)
	}
}

func TestValidateBackendTreatsStagingAsStrict(t *testing.T) {
	cfg := &Config{
		Env:              "staging",
		JWTSecret:        "short",
		PostgresPassword: "prod-db-password-at-least-16-chars",
	}

	err := cfg.ValidateBackend()
	if err == nil {
		t.Fatal("expected staging weak secret to be rejected")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET error, got %q", err.Error())
	}
}
