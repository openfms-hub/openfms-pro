package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDriverLicenseStatusBoundaries(t *testing.T) {
	now := time.Date(2026, time.July, 15, 18, 30, 0, 0, time.FixedZone("CST", 8*60*60))
	date := func(year int, month time.Month, day int) *time.Time {
		value := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		return &value
	}

	tests := []struct {
		name   string
		expiry *time.Time
		want   string
	}{
		{name: "missing", want: "missing"},
		{name: "expired yesterday", expiry: date(2026, time.July, 14), want: "expired"},
		{name: "expires today", expiry: date(2026, time.July, 15), want: "expiring"},
		{name: "expires in thirty days", expiry: date(2026, time.August, 14), want: "expiring"},
		{name: "valid after thirty days", expiry: date(2026, time.August, 15), want: "valid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DriverLicenseStatus(tt.expiry, now); got != tt.want {
				t.Fatalf("DriverLicenseStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDriverRepositoryScopedManagementLifecycle(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID, actorID := uuid.New(), uuid.New()
	rootID, eastID, eastChildID, westID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	assetTypeID, eastAssetID, westAssetID := uuid.Nil, uuid.New(), uuid.New()
	seedTenant(t, db, tenantID, "driver-management-"+tenantID.String())
	seedAccount(t, db, tenantID, actorID, "driver-actor-"+actorID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "driver-root", Type: "company", Path: "/driver-root", Depth: 0},
		{ID: eastID, TenantID: tenantID, ParentID: &rootID, Name: "East", Code: "driver-east", Type: "fleet", Path: "/driver-root/east", Depth: 1},
		{ID: eastChildID, TenantID: tenantID, ParentID: &eastID, Name: "East Child", Code: "driver-east-child", Type: "department", Path: "/driver-root/east/child", Depth: 2},
		{ID: westID, TenantID: tenantID, ParentID: &rootID, Name: "West", Code: "driver-west", Type: "fleet", Path: "/driver-root/west", Depth: 1},
	})
	if err := db.QueryRowContext(ctx, `SELECT id FROM asset_types WHERE code='vehicle'`).Scan(&assetTypeID); err != nil {
		t.Fatalf("load vehicle asset type: %v", err)
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO assets(id,tenant_id,org_id,asset_type_id,name,code,status,lifecycle_status)
		VALUES ($1,$2,$3,$4,'East Vehicle','DRV-EAST','active','operating'),
		       ($5,$2,$6,$4,'West Vehicle','DRV-WEST','active','operating')`,
		eastAssetID, tenantID, eastChildID, assetTypeID, westAssetID, westID,
	)
	if err != nil {
		t.Fatalf("seed assets: %v", err)
	}
	t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, tenantID) })

	repo := NewDriverRepository(db)
	tenantScope := &AccountScope{TenantID: tenantID, HasTenantScope: true}
	eastScope := &AccountScope{TenantID: tenantID, RootOrganizationIDs: []uuid.UUID{eastID}, OrganizationIDs: []uuid.UUID{eastID, eastChildID}}
	westScope := &AccountScope{TenantID: tenantID, RootOrganizationIDs: []uuid.UUID{westID}, OrganizationIDs: []uuid.UUID{westID}}
	noneScope := &AccountScope{TenantID: tenantID}

	expiry := time.Now().UTC().AddDate(1, 0, 0)
	eastDriver, err := repo.Create(ctx, tenantID, actorID, DriverCreate{
		OrgID: &eastChildID,
		Name:  "  East Driver  ", Phone: "13800000001", Email: "EAST@EXAMPLE.COM",
		EmployeeNo: "DRV-TEST-001", LicenseNo: "LIC-TEST-001", LicenseClass: "B2", LicenseExpiry: &expiry,
	}, eastScope)
	if err != nil {
		t.Fatalf("Create east driver: %v", err)
	}
	if eastDriver.Name != "East Driver" || eastDriver.Email != "east@example.com" || eastDriver.LicenseClass != "b2" {
		t.Fatalf("driver fields were not normalized: %#v", eastDriver)
	}

	unassigned, err := repo.Create(ctx, tenantID, actorID, DriverCreate{Name: "Unassigned Driver", EmployeeNo: "DRV-TEST-002"}, tenantScope)
	if err != nil {
		t.Fatalf("Create unassigned driver: %v", err)
	}
	if _, err = repo.Create(ctx, tenantID, actorID, DriverCreate{Name: "Forbidden Unassigned", EmployeeNo: "DRV-TEST-003"}, eastScope); !errors.Is(err, ErrDriverOutOfScope) {
		t.Fatalf("expected unassigned organization-scope create rejection, got %v", err)
	}
	if _, err = repo.Create(ctx, tenantID, actorID, DriverCreate{OrgID: &westID, Name: "Forbidden West", EmployeeNo: "DRV-TEST-004"}, eastScope); !errors.Is(err, ErrDriverOutOfScope) {
		t.Fatalf("expected west organization-scope create rejection, got %v", err)
	}

	if _, err = repo.Create(ctx, tenantID, actorID, DriverCreate{OrgID: &eastID, Name: "Duplicate Employee", EmployeeNo: "DRV-TEST-001"}, tenantScope); !errors.Is(err, ErrDriverEmployeeNoConflict) {
		t.Fatalf("expected employee number conflict, got %v", err)
	}
	if _, err = repo.Create(ctx, tenantID, actorID, DriverCreate{OrgID: &eastID, Name: "Duplicate License", EmployeeNo: "DRV-TEST-005", LicenseNo: "LIC-TEST-001"}, tenantScope); !errors.Is(err, ErrDriverLicenseNoConflict) {
		t.Fatalf("expected license number conflict, got %v", err)
	}

	eastPage, err := repo.ListManagement(ctx, tenantID, DriverListFilter{Page: PageRequest{Page: 1, PageSize: 10}, OrganizationID: &eastID, Keyword: "lic-test", Status: "active", LicenseStatus: "valid"}, eastScope)
	if err != nil {
		t.Fatalf("ListManagement east: %v", err)
	}
	if eastPage.Pagination.Total != 1 || len(eastPage.Items) != 1 || eastPage.Items[0].ID != eastDriver.ID {
		t.Fatalf("unexpected east driver page: %#v", eastPage)
	}
	nonePage, err := repo.ListManagement(ctx, tenantID, DriverListFilter{Page: PageRequest{Page: 1, PageSize: 10}}, noneScope)
	if err != nil || nonePage.Pagination.Total != 0 || len(nonePage.Items) != 0 {
		t.Fatalf("no-scope account must see an empty page: %#v err=%v", nonePage, err)
	}
	if _, err = repo.GetDetail(ctx, tenantID, eastDriver.ID, westScope); !errors.Is(err, ErrNotFound) {
		t.Fatalf("west scope must not read east driver, got %v", err)
	}
	if _, err = repo.GetDetail(ctx, tenantID, unassigned.ID, eastScope); !errors.Is(err, ErrNotFound) {
		t.Fatalf("organization scope must not read unassigned driver, got %v", err)
	}

	updated, err := repo.Update(ctx, tenantID, actorID, eastDriver.ID, DriverUpdate{
		OrgID: &eastID, Name: "East Driver Updated", Phone: "13800000002", Email: "updated@example.com",
		LicenseNo: "LIC-TEST-001", LicenseClass: "a2", LicenseExpiry: &expiry,
	}, eastScope)
	if err != nil {
		t.Fatalf("Update east driver: %v", err)
	}
	if updated.Name != "East Driver Updated" || updated.OrgID == nil || *updated.OrgID != eastID {
		t.Fatalf("unexpected updated driver: %#v", updated)
	}
	if _, err = repo.Update(ctx, tenantID, actorID, eastDriver.ID, DriverUpdate{OrgID: &westID, Name: "Move West"}, eastScope); !errors.Is(err, ErrDriverOutOfScope) {
		t.Fatalf("expected out-of-scope move rejection, got %v", err)
	}

	now := time.Now().UTC().Add(-time.Hour)
	assignmentID := uuid.New()
	_, err = db.ExecContext(ctx, `INSERT INTO driver_asset_assignments(id,tenant_id,driver_id,asset_id,assignment_type,effective_from) VALUES($1,$2,$3,$4,'primary',$5)`, assignmentID, tenantID, eastDriver.ID, eastAssetID, now)
	if err != nil {
		t.Fatalf("seed current assignment: %v", err)
	}
	detail, err := repo.GetDetail(ctx, tenantID, eastDriver.ID, eastScope)
	if err != nil {
		t.Fatalf("GetDetail with assignment: %v", err)
	}
	if detail.ActiveAssignmentCount != 1 || len(detail.CurrentAssets) != 1 || detail.CurrentAssets[0].AssetID != eastAssetID {
		t.Fatalf("unexpected current assignment summary: %#v", detail)
	}

	if err = repo.Suspend(ctx, tenantID, actorID, eastDriver.ID, eastScope); err != nil {
		t.Fatalf("Suspend: %v", err)
	}
	if err = repo.Suspend(ctx, tenantID, actorID, eastDriver.ID, eastScope); !errors.Is(err, ErrInvalidDriverStatus) {
		t.Fatalf("expected repeated suspend rejection, got %v", err)
	}
	if err = repo.Enable(ctx, tenantID, actorID, eastDriver.ID, eastScope); err != nil {
		t.Fatalf("Enable suspended driver: %v", err)
	}
	if err = repo.Disable(ctx, tenantID, actorID, eastDriver.ID, eastScope); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if err = repo.Enable(ctx, tenantID, actorID, eastDriver.ID, eastScope); err != nil {
		t.Fatalf("Enable inactive driver: %v", err)
	}

	var auditCount int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE tenant_id=$1 AND resource_id=$2 AND action LIKE 'driver.%'`, tenantID, eastDriver.ID).Scan(&auditCount); err != nil {
		t.Fatalf("count driver audits: %v", err)
	}
	if auditCount != 6 {
		t.Fatalf("expected six driver audit rows, got %d", auditCount)
	}
}
