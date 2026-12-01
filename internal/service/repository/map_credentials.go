package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const BrowserCredentialSourceTenant = "tenant"

// BrowserCredentials are the keys a map SDK needs in the browser. Fields carry
// json:"-" so they cannot be serialized into an API response by accident;
// handlers must copy values into an explicit response type.
type BrowserCredentials struct {
	Key string `json:"-"`
	// SecurityCode is only used server-side by the map proxy and is never sent to browsers.
	SecurityCode string `json:"-"`
	Source       string `json:"-"`
}

// mapProviderBrowserKeyName returns which secret holds the browser-side key.
func mapProviderBrowserKeyName(code string) string {
	switch code {
	case "amap", "google":
		return "api_key"
	case "baidu":
		return "ak"
	default:
		return ""
	}
}

// browserCredentialsFromSecrets is the single place that decides which stored
// secrets become browser credentials. A future system-key fallback or metering
// hook changes this path only.
func browserCredentialsFromSecrets(code string, secrets map[string]string) (BrowserCredentials, error) {
	keyName := mapProviderBrowserKeyName(code)
	if keyName == "" {
		return BrowserCredentials{}, ErrInvalidArgument
	}
	for _, required := range mapProviderRequiredSecretKeys(code) {
		if strings.TrimSpace(secrets[required]) == "" {
			return BrowserCredentials{}, ErrMapProviderCredentialRequired
		}
	}
	creds := BrowserCredentials{
		Key:    strings.TrimSpace(secrets[keyName]),
		Source: BrowserCredentialSourceTenant,
	}
	if code == "amap" {
		creds.SecurityCode = strings.TrimSpace(secrets["security_js_code"])
	}
	return creds, nil
}

// ResolveBrowserCredentials loads the tenant's credentials for a provider.
func (r *pgMapSettingsRepository) ResolveBrowserCredentials(ctx context.Context, tenantID uuid.UUID, providerCode string) (BrowserCredentials, error) {
	if tenantID == uuid.Nil || mapProviderBrowserKeyName(providerCode) == "" {
		return BrowserCredentials{}, ErrInvalidArgument
	}
	var providerID uuid.UUID
	if err := r.db.QueryRowContext(ctx, `SELECT id FROM map_providers WHERE code = $1`, providerCode).Scan(&providerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BrowserCredentials{}, ErrNotFound
		}
		return BrowserCredentials{}, fmt.Errorf("lookup map provider: %w", err)
	}
	provider, secrets, err := r.loadProviderConfig(ctx, tenantID, providerID)
	if err != nil {
		return BrowserCredentials{}, err
	}
	if !provider.Enabled {
		return BrowserCredentials{}, ErrMapProviderDisabled
	}
	return browserCredentialsFromSecrets(providerCode, secrets)
}
