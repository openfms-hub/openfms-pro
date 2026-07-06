package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestRoleRepositoryListReturnsEmptySlice(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New().String()

	repo := NewRoleRepository(db)
	roles, err := repo.List(ctx, tenantID)
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if roles == nil {
		t.Fatal("expected empty slice, got nil")
	}
	if len(roles) != 0 {
		t.Fatalf("expected 0 roles, got %d", len(roles))
	}
}

func TestRoleRepositoryUsesTenantUUIDAndAccountRoles(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()
	roleID := uuid.New()
	permissionID := uuid.New()
	slug := "role-target-test-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Role Target Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO accounts (id, tenant_id, username, password_hash, status)
		VALUES ($1, $2, 'role-account', 'hash', 'active')`,
		accountID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO roles (id, name, tenant_id, tenant_uuid, code, created_at)
		VALUES ($1, 'Target Admin', 'legacy-slug-that-should-not-match', $2, 'target-admin', NOW())`,
		roleID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed role: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO permissions (id, name, description, code, module)
		VALUES ($1, $2, 'Target permission', $2, 'target')
		ON CONFLICT (name) DO UPDATE
		SET code = EXCLUDED.code,
		    module = EXCLUDED.module`,
		permissionID, "target:test:"+permissionID.String(),
	)
	if err != nil {
		t.Fatalf("seed permission: %v", err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)`, roleID, permissionID)
	if err != nil {
		t.Fatalf("seed role permission: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO account_roles (tenant_id, account_id, role_id, scope_type)
		VALUES ($1, $2, $3, 'tenant')`,
		tenantID, accountID, roleID,
	)
	if err != nil {
		t.Fatalf("seed account role: %v", err)
	}

	repo := NewRoleRepository(db)
	roles, err := repo.List(ctx, tenantID.String())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(roles) != 1 {
		t.Fatalf("expected 1 role from tenant_uuid, got %d", len(roles))
	}
	if roles[0].ID != roleID {
		t.Fatalf("expected role id %s, got %s", roleID, roles[0].ID)
	}
	if roles[0].TenantID != tenantID.String() {
		t.Fatalf("expected tenant uuid string %s, got %q", tenantID, roles[0].TenantID)
	}

	perms, err := repo.GetUserPermissions(ctx, accountID)
	if err != nil {
		t.Fatalf("GetUserPermissions returned error: %v", err)
	}
	if len(perms) != 1 || perms[0] != "target:test:"+permissionID.String() {
		t.Fatalf("expected account_roles permission, got %#v", perms)
	}
}
