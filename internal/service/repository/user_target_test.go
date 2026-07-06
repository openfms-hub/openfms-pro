package repository

import (
	"context"
	"errors"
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

func TestUserRepositoryCreateUpdateDeleteUsesAccounts(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()
	slug := "account-crud-test-" + tenantID.String()
	username := "account-crud-" + accountID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Account CRUD Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	repo := NewUserRepository(db)
	user := &User{
		ID:           accountID,
		Username:     username,
		PasswordHash: "hash-v1",
		Email:        "crud@example.com",
		DisplayName:  "CRUD User",
		TenantID:     tenantID.String(),
	}
	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	var accountCount int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM accounts
		WHERE id = $1 AND tenant_id = $2 AND username = $3 AND status = 'active'`,
		accountID, tenantID, username,
	).Scan(&accountCount); err != nil {
		t.Fatalf("count account: %v", err)
	}
	if accountCount != 1 {
		t.Fatalf("expected account row, got %d", accountCount)
	}

	var legacyUsersTableExists bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('public.users') IS NOT NULL`).Scan(&legacyUsersTableExists); err != nil {
		t.Fatalf("check legacy users table: %v", err)
	}
	if legacyUsersTableExists {
		var legacyCount int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = $1`, accountID).Scan(&legacyCount); err != nil {
			t.Fatalf("count legacy user: %v", err)
		}
		if legacyCount != 0 {
			t.Fatalf("expected no legacy users row, got %d", legacyCount)
		}
	}

	user.Email = "updated@example.com"
	user.DisplayName = "Updated User"
	user.PasswordHash = "hash-v2"
	if err := repo.Update(ctx, user); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}

	var email, displayName, passwordHash string
	if err := db.QueryRowContext(ctx, `
		SELECT email, display_name, password_hash FROM accounts WHERE id = $1 AND tenant_id = $2`,
		accountID, tenantID,
	).Scan(&email, &displayName, &passwordHash); err != nil {
		t.Fatalf("read updated account: %v", err)
	}
	if email != "updated@example.com" || displayName != "Updated User" || passwordHash != "hash-v2" {
		t.Fatalf("unexpected updated account values: email=%q display_name=%q password=%q", email, displayName, passwordHash)
	}

	if err := repo.Delete(ctx, accountID); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	var status string
	if err := db.QueryRowContext(ctx, `SELECT status FROM accounts WHERE id = $1 AND tenant_id = $2`, accountID, tenantID).Scan(&status); err != nil {
		t.Fatalf("read disabled account: %v", err)
	}
	if status != "disabled" {
		t.Fatalf("expected disabled account, got %q", status)
	}

	_, err = repo.GetByID(ctx, accountID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected disabled account to be hidden as ErrNotFound, got %v", err)
	}
}
