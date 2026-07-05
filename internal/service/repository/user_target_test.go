package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestUserRepositoryGetByUsernameUsesAccountsTenantUUID(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()
	slug := "account-test-" + tenantID.String()
	username := "account-user-" + accountID.String()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Account Test Tenant', 'active')
		ON CONFLICT (slug) DO UPDATE
		SET name = EXCLUDED.name,
		    status = EXCLUDED.status`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO accounts (id, tenant_id, username, password_hash, email, display_name, status)
		VALUES ($1, $2, $3, 'hash', 'account@example.com', 'Account User', 'active')
		ON CONFLICT (tenant_id, username) DO UPDATE
		SET password_hash = EXCLUDED.password_hash,
		    email = EXCLUDED.email,
		    display_name = EXCLUDED.display_name,
		    status = EXCLUDED.status`,
		accountID, tenantID, username,
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}

	repo := NewUserRepository(db)
	user, err := repo.GetByUsername(ctx, username)
	if err != nil {
		t.Fatalf("GetByUsername returned error: %v", err)
	}

	if user.ID != accountID {
		t.Fatalf("expected account id %s, got %s", accountID, user.ID)
	}
	if user.TenantUUID != tenantID {
		t.Fatalf("expected tenant uuid %s, got %s", tenantID, user.TenantUUID)
	}
	if user.TenantID != slug {
		t.Fatalf("expected tenant slug %s, got %q", slug, user.TenantID)
	}
}
