package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestRoleRepositoryPermissionsBindingsAndProtection(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID, actorID, targetID, adminRoleID, orgID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	slug := "role-management-" + tenantID.String()
	_, err := db.ExecContext(ctx, `INSERT INTO tenants(id,slug,name,status) VALUES($1,$2,'Role Test','active')`, tenantID, slug)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, tenantID) })
	_, err = db.ExecContext(ctx, `INSERT INTO accounts(id,tenant_id,username,password_hash,status) VALUES($1,$2,$3,'hash','active'),($4,$2,$5,'hash','active')`, actorID, tenantID, "actor-"+actorID.String(), targetID, "target-"+targetID.String())
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO roles(id,name,code,tenant_uuid,is_system,status) VALUES($1,'Admin','admin',$2,true,'active')`, adminRoleID, tenantID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO account_roles(tenant_id,account_id,role_id,scope_type) VALUES($1,$2,$3,'tenant')`, tenantID, actorID, adminRoleID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO organizations(id,tenant_id,name,code,type,status,path,depth) VALUES($1,$2,'Operations','OPS','department','active','/OPS',1)`, orgID, tenantID)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRoleRepository(db)
	custom := &Role{Name: "Dispatcher", Code: "dispatcher", Description: "Dispatch operations"}
	if err = repo.CreateManagement(ctx, tenantID, actorID, custom); err != nil {
		t.Fatalf("CreateManagement: %v", err)
	}
	duplicate := &Role{Name: "Duplicate", Code: "dispatcher"}
	if err = repo.CreateManagement(ctx, tenantID, actorID, duplicate); !errors.Is(err, ErrRoleCodeConflict) {
		t.Fatalf("expected code conflict, got %v", err)
	}
	permissions, err := repo.ListPermissions(ctx, PermissionListFilter{})
	if err != nil || len(permissions) == 0 {
		t.Fatalf("ListPermissions: count=%d err=%v", len(permissions), err)
	}
	permissionID := permissions[0].ID
	if err = repo.ReplacePermissions(ctx, tenantID, actorID, custom.ID, []uuid.UUID{permissionID, permissionID}); err != nil {
		t.Fatalf("ReplacePermissions: %v", err)
	}
	detail, err := repo.GetManagementDetail(ctx, tenantID, custom.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Permissions) != 1 {
		t.Fatalf("expected deduplicated permission, got %d", len(detail.Permissions))
	}
	if err = repo.ReplacePermissions(ctx, tenantID, actorID, adminRoleID, []uuid.UUID{permissionID}); !errors.Is(err, ErrSystemRoleProtected) {
		t.Fatalf("expected system role protection, got %v", err)
	}

	binding := AccountRoleBinding{RoleID: custom.ID, ScopeType: "organization", ScopeID: &orgID}
	if err = repo.ReplaceAccountRoleBindings(ctx, tenantID, actorID, targetID, []AccountRoleBinding{binding, binding}); err != nil {
		t.Fatalf("ReplaceAccountRoleBindings: %v", err)
	}
	bindings, err := repo.ListAccountRoleBindings(ctx, tenantID, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if len(bindings) != 1 || bindings[0].ScopeName != "Operations" {
		t.Fatalf("unexpected bindings: %#v", bindings)
	}
	if err = repo.Archive(ctx, tenantID, actorID, custom.ID); !errors.Is(err, ErrRoleInUse) {
		t.Fatalf("expected in-use protection, got %v", err)
	}
	if err = repo.ReplaceAccountRoleBindings(ctx, tenantID, actorID, targetID, nil); err != nil {
		t.Fatalf("clear bindings: %v", err)
	}
	if err = repo.Archive(ctx, tenantID, actorID, custom.ID); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if err = repo.ReplaceAccountRoleBindings(ctx, tenantID, actorID, actorID, nil); !errors.Is(err, ErrAccountSelfProtected) {
		t.Fatalf("expected current account protection, got %v", err)
	}

	var audits int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE tenant_id=$1 AND action IN ('role.created','role.permissions_replaced','account.role_bindings_replaced','role.archived')`, tenantID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 5 {
		t.Fatalf("expected five audit rows, got %d", audits)
	}
}

func TestRoleRepositoryRejectsInvalidOrganizationBindingWithoutReplacingExisting(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID, actorID, targetID, roleID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	slug := "binding-rollback-" + tenantID.String()
	_, err := db.ExecContext(ctx, `INSERT INTO tenants(id,slug,name,status) VALUES($1,$2,'Binding Test','active')`, tenantID, slug)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, tenantID) })
	_, err = db.ExecContext(ctx, `INSERT INTO accounts(id,tenant_id,username,password_hash,status) VALUES($1,$2,$3,'hash','active'),($4,$2,$5,'hash','active')`, actorID, tenantID, "actor-"+actorID.String(), targetID, "target-"+targetID.String())
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO roles(id,name,code,tenant_uuid,is_system,status) VALUES($1,'Viewer','viewer',$2,false,'active')`, roleID, tenantID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO account_roles(tenant_id,account_id,role_id,scope_type) VALUES($1,$2,$3,'tenant')`, tenantID, targetID, roleID)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRoleRepository(db)
	missing := uuid.New()
	err = repo.ReplaceAccountRoleBindings(ctx, tenantID, actorID, targetID, []AccountRoleBinding{{RoleID: roleID, ScopeType: "organization", ScopeID: &missing}})
	if !errors.Is(err, ErrInvalidRoleBinding) {
		t.Fatalf("expected invalid binding, got %v", err)
	}
	bindings, err := repo.ListAccountRoleBindings(ctx, tenantID, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if len(bindings) != 1 || bindings[0].ScopeType != "tenant" {
		t.Fatalf("old binding was not preserved: %#v", bindings)
	}
}
