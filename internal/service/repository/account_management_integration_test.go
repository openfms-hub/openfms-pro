package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestAccountRepositoryLifecycleAndSafety(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID, actorID, targetID, adminRoleID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	_, err := db.ExecContext(ctx, `INSERT INTO tenants(id,slug,name,status,default_locale,default_timezone) VALUES($1,$2,'Account Management Test','active','zh-CN','Asia/Shanghai')`, tenantID, "account-management-"+tenantID.String())
	if err != nil {
		t.Fatalf("seed account management data: %v", err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO accounts(id,tenant_id,username,password_hash,status) VALUES ($1,$2,$3,'actor-hash','active'),($4,$2,$5,'target-hash','active')`, actorID, tenantID, "actor-"+actorID.String(), targetID, "target-"+targetID.String())
	if err != nil {
		t.Fatalf("seed accounts: %v", err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO roles(id,tenant_uuid,name,code,status,is_system) VALUES($1,$2,'Admin','admin','active',true)`, adminRoleID, tenantID)
	if err != nil {
		t.Fatalf("seed role: %v", err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO account_roles(tenant_id,account_id,role_id,scope_type) VALUES($1,$2,$4,'tenant'),($1,$3,$4,'tenant')`, tenantID, actorID, targetID, adminRoleID)
	if err != nil {
		t.Fatalf("seed bindings: %v", err)
	}
	t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, tenantID) })

	repo := NewAccountRepository(db)
	result, err := repo.ListManagement(ctx, tenantID, AccountListFilter{Page: PageRequest{Page: 1, PageSize: 10}, RoleCode: "admin", ScopeType: "tenant", Sort: "username"})
	if err != nil {
		t.Fatalf("ListManagement: %v", err)
	}
	if len(result.Items) != 2 || result.Pagination.Total != 2 {
		t.Fatalf("unexpected account list: items=%d total=%d", len(result.Items), result.Pagination.Total)
	}
	if len(result.Items[0].RoleCodes) != 1 || result.Items[0].RoleCodes[0] != "admin" {
		t.Fatalf("missing role summary: %#v", result.Items[0].RoleCodes)
	}

	updated, err := repo.UpdateProfile(ctx, tenantID, actorID, targetID, AccountProfileUpdate{DisplayName: "Target User", Email: "TARGET@example.com", Phone: "10086", Locale: "en-US", Timezone: "UTC"})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if updated.Email != "target@example.com" || updated.DisplayName != "Target User" {
		t.Fatalf("unexpected profile: %#v", updated)
	}

	if err = repo.ResetPassword(ctx, tenantID, actorID, targetID, "new-hash"); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	auth, err := repo.GetAuthStateByID(ctx, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if auth.AuthVersion != 2 || auth.PasswordHash != "new-hash" {
		t.Fatalf("password reset did not invalidate auth: version=%d hash=%q", auth.AuthVersion, auth.PasswordHash)
	}

	if err = repo.Disable(ctx, tenantID, actorID, targetID); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	auth, err = repo.GetAuthStateByID(ctx, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if auth.Status != "disabled" || auth.AuthVersion != 3 {
		t.Fatalf("unexpected disabled auth state: status=%s version=%d", auth.Status, auth.AuthVersion)
	}
	if err = repo.Enable(ctx, tenantID, actorID, targetID); err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if err = repo.Disable(ctx, tenantID, actorID, actorID); !errors.Is(err, ErrAccountSelfProtected) {
		t.Fatalf("expected self protection, got %v", err)
	}

	var auditCount int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE tenant_id=$1 AND resource_id=$2 AND action IN ('account.updated','account.password_reset','account.disabled','account.enabled')`, tenantID, targetID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 4 {
		t.Fatalf("expected four audit rows, got %d", auditCount)
	}

	_, err = db.ExecContext(ctx, `DELETE FROM account_roles WHERE tenant_id=$1 AND account_id=$2`, tenantID, actorID)
	if err != nil {
		t.Fatal(err)
	}
	if err = repo.Disable(ctx, tenantID, actorID, targetID); !errors.Is(err, ErrLastTenantAdministrator) {
		t.Fatalf("expected last administrator protection, got %v", err)
	}
}

func TestAccountRepositoryCreateUsesTenantDefaultsAndDetectsConflicts(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	slug := "account-create-" + tenantID.String()
	_, err := db.ExecContext(ctx, `INSERT INTO tenants(id,slug,name,status,default_locale,default_timezone) VALUES($1,$2,'Create Test','active','zh-CN','Asia/Shanghai')`, tenantID, slug)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, tenantID) })
	repo := NewAccountRepository(db)
	account := &Account{TenantID: tenantID, Username: "test.account", PasswordHash: "hash", Email: "USER@EXAMPLE.COM"}
	if err = repo.CreateAccount(ctx, uuid.Nil, account); err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	if account.Locale != "zh-CN" || account.Timezone != "Asia/Shanghai" || account.Email != "user@example.com" {
		t.Fatalf("defaults not applied: %#v", account)
	}
	duplicate := &Account{TenantID: tenantID, Username: "test.account", PasswordHash: "hash"}
	if err = repo.CreateAccount(ctx, uuid.Nil, duplicate); !errors.Is(err, ErrAccountUsernameConflict) {
		t.Fatalf("expected username conflict, got %v", err)
	}
}
