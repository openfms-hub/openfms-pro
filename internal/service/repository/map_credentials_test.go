package repository

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestBrowserCredentialsFromSecrets(t *testing.T) {
	t.Run("amap needs key and security code", func(t *testing.T) {
		creds, err := browserCredentialsFromSecrets("amap", map[string]string{"api_key": " K1 ", "security_js_code": "S1"})
		if err != nil || creds.Key != "K1" || creds.SecurityCode != "S1" || creds.Source != BrowserCredentialSourceTenant {
			t.Fatalf("unexpected result %#v err=%v", creds, err)
		}
	})
	t.Run("amap without security code is incomplete", func(t *testing.T) {
		if _, err := browserCredentialsFromSecrets("amap", map[string]string{"api_key": "K1"}); !errors.Is(err, ErrMapProviderCredentialRequired) {
			t.Fatalf("expected credential required, got %v", err)
		}
	})
	t.Run("baidu uses ak and has no security code", func(t *testing.T) {
		creds, err := browserCredentialsFromSecrets("baidu", map[string]string{"ak": "AK1", "security_js_code": "ignored"})
		if err != nil || creds.Key != "AK1" || creds.SecurityCode != "" {
			t.Fatalf("unexpected result %#v err=%v", creds, err)
		}
	})
	t.Run("google uses api_key", func(t *testing.T) {
		creds, err := browserCredentialsFromSecrets("google", map[string]string{"api_key": "G1"})
		if err != nil || creds.Key != "G1" {
			t.Fatalf("unexpected result %#v err=%v", creds, err)
		}
	})
	t.Run("blank value counts as missing", func(t *testing.T) {
		if _, err := browserCredentialsFromSecrets("google", map[string]string{"api_key": "   "}); !errors.Is(err, ErrMapProviderCredentialRequired) {
			t.Fatalf("expected credential required, got %v", err)
		}
	})
	t.Run("providers without browser key are rejected", func(t *testing.T) {
		for _, code := range []string{"osm", "mapbox", ""} {
			if _, err := browserCredentialsFromSecrets(code, map[string]string{"api_key": "x"}); !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("%q: expected invalid argument, got %v", code, err)
			}
		}
	})
}

func TestBrowserCredentialsNeverSerialize(t *testing.T) {
	raw, err := json.Marshal(BrowserCredentials{Key: "K1", SecurityCode: "S1", Source: "tenant"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("credentials must not serialize, got %s", raw)
	}
}
