package config

import (
	"strings"
	"testing"
)

func TestGatewayCredentialCapacityParsing(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		want      int
		wantError bool
	}{
		{name: "unset", want: 10000},
		{name: "empty", value: "", want: 10000},
		{name: "valid", value: "25000", want: 25000},
		{name: "invalid", value: "abc", wantError: true},
		{name: "overflow", value: "999999999999999999999999", wantError: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "unset" {
				t.Setenv("GATEWAY_JTT808_CREDENTIAL_CAPACITY", "")
			} else {
				t.Setenv("GATEWAY_JTT808_CREDENTIAL_CAPACITY", tc.value)
			}
			cfg := Load()
			err := cfg.ValidateGateway()
			if tc.wantError {
				if err == nil || !strings.Contains(err.Error(), "GATEWAY_JTT808_CREDENTIAL_CAPACITY must be an integer") {
					t.Fatalf("ValidateGateway error = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateGateway: %v", err)
			}
			if cfg.GatewayJTT808CredentialCapacity != tc.want {
				t.Fatalf("capacity = %d, want %d", cfg.GatewayJTT808CredentialCapacity, tc.want)
			}
		})
	}
}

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
