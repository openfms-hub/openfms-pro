package repository

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDriverAssignmentRepositoryLifecycleScopeAndConflicts(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID, actorID := uuid.New(), uuid.New()
	rootID, eastID, eastChildID, westID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	eastDriverID, secondEastDriverID, westDriverID, unassignedDriverID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	eastAssetID, secondEastAssetID, westAssetID, unassignedAssetID := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	seedTenant(t, db, tenantID, "assignment-management-"+tenantID.String())
	seedAccount(t, db, tenantID, actorID, "assignment-actor-"+actorID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "assignment-root", Type: "company", Path: "/assignment-root", Depth: 0},
		{ID: eastID, TenantID: tenantID, ParentID: &rootID, Name: "East", Code: "assignment-east", Type: "fleet", Path: "/assignment-root/east", Depth: 1},
		{ID: eastChildID, TenantID: tenantID, ParentID: &eastID, Name: "East Child", Code: "assignment-east-child", Type: "department", Path: "/assignment-root/east/child", Depth: 2},
		{ID: westID, TenantID: tenantID, ParentID: &rootID, Name: "West", Code: "assignment-west", Type: "fleet", Path: "/assignment-root/west", Depth: 1},
	})
	seedAssignmentDriver(t, db, tenantID, eastChildID, eastDriverID, "East Driver", "ASG-E-1")
	seedAssignmentDriver(t, db, tenantID, eastID, secondEastDriverID, "Second East Driver", "ASG-E-2")
	seedAssignmentDriver(t, db, tenantID, westID, westDriverID, "West Driver", "ASG-W-1")
	seedUnassignedAssignmentDriver(t, db, tenantID, unassignedDriverID, "Unassigned Driver", "ASG-U-1")
	seedAssignmentAsset(t, db, tenantID, &eastChildID, eastAssetID, "ASG-EAST-1", "East Asset")
	seedAssignmentAsset(t, db, tenantID, &eastID, secondEastAssetID, "ASG-EAST-2", "Second East Asset")
	seedAssignmentAsset(t, db, tenantID, &westID, westAssetID, "ASG-WEST-1", "West Asset")
	seedAssignmentAsset(t, db, tenantID, nil, unassignedAssetID, "ASG-UNASSIGNED-1", "Unassigned Asset")
	t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, tenantID) })

	repo := NewDriverAssignmentRepository(db)
	tenantScope := &AccountScope{TenantID: tenantID, HasTenantScope: true}
	eastScope := &AccountScope{TenantID: tenantID, RootOrganizationIDs: []uuid.UUID{eastID}, OrganizationIDs: []uuid.UUID{eastID, eastChildID}}
	westScope := &AccountScope{TenantID: tenantID, RootOrganizationIDs: []uuid.UUID{westID}, OrganizationIDs: []uuid.UUID{westID}}
	noneScope := &AccountScope{TenantID: tenantID}
	now := time.Now().UTC().Truncate(time.Second)

	adjacent, err := repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: eastDriverID, AssetID: eastAssetID, AssignmentType: "shift",
		EffectiveFrom: now.Add(-72 * time.Hour), EffectiveTo: timePointer(now.Add(-48 * time.Hour)),
	}, eastScope)
	if err != nil {
		t.Fatalf("create adjacent predecessor: %v", err)
	}
	ended, err := repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: eastDriverID, AssetID: eastAssetID, AssignmentType: "primary",
		EffectiveFrom: now.Add(-48 * time.Hour), EffectiveTo: timePointer(now.Add(-24 * time.Hour)),
	}, eastScope)
	if err != nil {
		t.Fatalf("create ended assignment: %v", err)
	}
	current, err := repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: eastDriverID, AssetID: eastAssetID, AssignmentType: "primary",
		EffectiveFrom: now.Add(-12 * time.Hour), EffectiveTo: timePointer(now.Add(12 * time.Hour)),
	}, eastScope)
	if err != nil {
		t.Fatalf("create current assignment: %v", err)
	}
	upcoming, err := repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: eastDriverID, AssetID: eastAssetID, AssignmentType: "temporary",
		EffectiveFrom: now.Add(24 * time.Hour), EffectiveTo: timePointer(now.Add(36 * time.Hour)),
	}, eastScope)
	if err != nil {
		t.Fatalf("create upcoming assignment: %v", err)
	}
	if adjacent.Status != "ended" || ended.Status != "ended" || current.Status != "current" || upcoming.Status != "upcoming" {
		t.Fatalf("unexpected derived statuses: adjacent=%s ended=%s current=%s upcoming=%s", adjacent.Status, ended.Status, current.Status, upcoming.Status)
	}
	paged, err := repo.ListManagement(ctx, tenantID, DriverAssignmentListFilter{Page: PageRequest{Page: 1, PageSize: 1}, DriverID: &eastDriverID, Sort: "effective_from:asc"}, eastScope)
	if err != nil || len(paged.Items) != 1 || paged.Items[0].ID != adjacent.ID || paged.Pagination.Total != 4 || paged.Pagination.TotalPages != 4 {
		t.Fatalf("unexpected assignment pagination/sort: %#v err=%v", paged, err)
	}

	for status, wantID := range map[string]uuid.UUID{"current": current.ID, "upcoming": upcoming.ID} {
		result, err := repo.ListManagement(ctx, tenantID, DriverAssignmentListFilter{Page: PageRequest{Page: 1, PageSize: 10}, DriverID: &eastDriverID, Status: status}, eastScope)
		if err != nil || len(result.Items) != 1 || result.Items[0].ID != wantID {
			t.Fatalf("unexpected %s list: %#v err=%v", status, result, err)
		}
	}
	endedResult, err := repo.ListManagement(ctx, tenantID, DriverAssignmentListFilter{Page: PageRequest{Page: 1, PageSize: 10}, DriverID: &eastDriverID, Status: "ended"}, eastScope)
	if err != nil || len(endedResult.Items) != 2 {
		t.Fatalf("expected two ended assignments, result=%#v err=%v", endedResult, err)
	}
	windowFrom, windowTo := now.Add(-13*time.Hour), now.Add(-11*time.Hour)
	windowResult, err := repo.ListManagement(ctx, tenantID, DriverAssignmentListFilter{Page: PageRequest{Page: 1, PageSize: 10}, From: &windowFrom, To: &windowTo}, eastScope)
	if err != nil || len(windowResult.Items) != 1 || windowResult.Items[0].ID != current.ID {
		t.Fatalf("unexpected time-window result: %#v err=%v", windowResult, err)
	}
	organizationResult, err := repo.ListManagement(ctx, tenantID, DriverAssignmentListFilter{Page: PageRequest{Page: 1, PageSize: 10}, OrganizationID: &eastID, AssignmentType: "temporary"}, eastScope)
	if err != nil || len(organizationResult.Items) != 1 || organizationResult.Items[0].ID != upcoming.ID {
		t.Fatalf("unexpected organization/type result: %#v err=%v", organizationResult, err)
	}
	if _, err = repo.ListManagement(ctx, tenantID, DriverAssignmentListFilter{OrganizationID: &westID}, eastScope); !errors.Is(err, ErrAssignmentOutOfScope) {
		t.Fatalf("expected out-of-scope organization filter rejection, got %v", err)
	}
	westResult, err := repo.ListManagement(ctx, tenantID, DriverAssignmentListFilter{Page: PageRequest{Page: 1, PageSize: 10}}, westScope)
	if err != nil || westResult.Pagination.Total != 0 {
		t.Fatalf("west scope must not see east assignments: %#v err=%v", westResult, err)
	}
	noneResult, err := repo.ListManagement(ctx, tenantID, DriverAssignmentListFilter{Page: PageRequest{Page: 1, PageSize: 10}}, noneScope)
	if err != nil || noneResult.Pagination.Total != 0 {
		t.Fatalf("no-scope account must see empty assignments: %#v err=%v", noneResult, err)
	}
	if _, err = repo.GetDetail(ctx, tenantID, current.ID, westScope); !errors.Is(err, ErrNotFound) {
		t.Fatalf("west scope must not read east assignment, got %v", err)
	}

	unassigned, err := repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: unassignedDriverID, AssetID: unassignedAssetID, AssignmentType: "primary",
		EffectiveFrom: now.Add(48 * time.Hour), EffectiveTo: timePointer(now.Add(60 * time.Hour)),
	}, tenantScope)
	if err != nil {
		t.Fatalf("tenant scope create unassigned assignment: %v", err)
	}
	if _, err = repo.GetDetail(ctx, tenantID, unassigned.ID, eastScope); !errors.Is(err, ErrNotFound) {
		t.Fatalf("organization scope must not read unassigned assignment, got %v", err)
	}
	if _, err = repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: unassignedDriverID, AssetID: unassignedAssetID, AssignmentType: "primary",
		EffectiveFrom: now.Add(72 * time.Hour), EffectiveTo: timePointer(now.Add(84 * time.Hour)),
	}, eastScope); !errors.Is(err, ErrAssignmentOutOfScope) {
		t.Fatalf("organization scope must not create unassigned assignment, got %v", err)
	}

	directAssetScope := &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{eastID, eastChildID}, AssetIDs: []uuid.UUID{westAssetID}}
	directAssignment, err := repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: secondEastDriverID, AssetID: westAssetID, AssignmentType: "temporary",
		EffectiveFrom: now.Add(48 * time.Hour), EffectiveTo: timePointer(now.Add(60 * time.Hour)),
	}, directAssetScope)
	if err != nil {
		t.Fatalf("create assignment with direct asset scope: %v", err)
	}
	if _, err = repo.GetDetail(ctx, tenantID, directAssignment.ID, eastScope); !errors.Is(err, ErrNotFound) {
		t.Fatalf("east organization scope without direct asset must not read assignment, got %v", err)
	}

	if _, err = repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: eastDriverID, AssetID: secondEastAssetID, AssignmentType: "temporary",
		EffectiveFrom: now.Add(-time.Hour), EffectiveTo: timePointer(now.Add(time.Hour)),
	}, eastScope); !errors.Is(err, ErrAssignmentDriverTimeConflict) {
		t.Fatalf("expected driver time conflict, got %v", err)
	}
	if _, err = repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: secondEastDriverID, AssetID: eastAssetID, AssignmentType: "temporary",
		EffectiveFrom: now.Add(-time.Hour), EffectiveTo: timePointer(now.Add(time.Hour)),
	}, eastScope); !errors.Is(err, ErrAssignmentAssetTimeConflict) {
		t.Fatalf("expected asset time conflict, got %v", err)
	}

	if _, err = db.ExecContext(ctx, `UPDATE drivers SET status='suspended' WHERE tenant_id=$1 AND id=$2`, tenantID, secondEastDriverID); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: secondEastDriverID, AssetID: secondEastAssetID, AssignmentType: "shift",
		EffectiveFrom: now.Add(72 * time.Hour), EffectiveTo: timePointer(now.Add(84 * time.Hour)),
	}, eastScope); !errors.Is(err, ErrAssignmentDriverInactive) {
		t.Fatalf("expected inactive driver rejection, got %v", err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE drivers SET status='active' WHERE tenant_id=$1 AND id=$2`, tenantID, secondEastDriverID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE assets SET status='inactive' WHERE tenant_id=$1 AND id=$2`, tenantID, secondEastAssetID); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{
		DriverID: secondEastDriverID, AssetID: secondEastAssetID, AssignmentType: "shift",
		EffectiveFrom: now.Add(72 * time.Hour), EffectiveTo: timePointer(now.Add(84 * time.Hour)),
	}, eastScope); !errors.Is(err, ErrAssignmentAssetInactive) {
		t.Fatalf("expected inactive asset rejection, got %v", err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE assets SET status='active' WHERE tenant_id=$1 AND id=$2`, tenantID, secondEastAssetID); err != nil {
		t.Fatal(err)
	}

	shortenedTo := now.Add(6 * time.Hour)
	shortened, err := repo.End(ctx, tenantID, actorID, current.ID, DriverAssignmentEnd{EffectiveTo: &shortenedTo}, eastScope)
	if err != nil {
		t.Fatalf("end current assignment: %v", err)
	}
	if shortened.EffectiveTo == nil || !shortened.EffectiveTo.Equal(shortenedTo) || shortened.Status != "current" {
		t.Fatalf("unexpected shortened assignment: %#v", shortened)
	}
	if _, err = repo.End(ctx, tenantID, actorID, ended.ID, DriverAssignmentEnd{}, eastScope); !errors.Is(err, ErrAssignmentAlreadyEnded) {
		t.Fatalf("expected already-ended rejection, got %v", err)
	}
	invalidEnd := current.EffectiveFrom
	if _, err = repo.End(ctx, tenantID, actorID, current.ID, DriverAssignmentEnd{EffectiveTo: &invalidEnd}, eastScope); !errors.Is(err, ErrInvalidAssignmentTime) {
		t.Fatalf("expected invalid end time rejection, got %v", err)
	}

	driverResult, err := NewDriverRepository(db).ListManagement(ctx, tenantID, DriverListFilter{Page: PageRequest{Page: 1, PageSize: 10}, DriverID: &eastDriverID}, eastScope)
	if err != nil || len(driverResult.Items) != 1 || driverResult.Items[0].ID != eastDriverID {
		t.Fatalf("driver exact filter did not return one scoped driver: %#v err=%v", driverResult, err)
	}

	var auditCount int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE tenant_id=$1 AND resource_type='driver_asset_assignment' AND action IN ('assignment.created','assignment.ended')`, tenantID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 7 {
		t.Fatalf("expected seven successful assignment audits, got %d", auditCount)
	}
}

func TestDriverAssignmentRepositoryConcurrentConflict(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID, actorID, orgID := uuid.New(), uuid.New(), uuid.New()
	driverID, assetID := uuid.New(), uuid.New()
	seedTenant(t, db, tenantID, "assignment-concurrency-"+tenantID.String())
	seedAccount(t, db, tenantID, actorID, "asg-concurrent-"+actorID.String())
	seedOrganizations(t, db, []testOrganization{{ID: orgID, TenantID: tenantID, Name: "Operations", Code: "assignment-concurrency", Type: "fleet", Path: "/assignment-concurrency", Depth: 0}})
	seedAssignmentDriver(t, db, tenantID, orgID, driverID, "Concurrent Driver", "ASG-CONCURRENT")
	seedAssignmentAsset(t, db, tenantID, &orgID, assetID, "ASG-CONCURRENT", "Concurrent Asset")
	t.Cleanup(func() { _, _ = db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, tenantID) })

	repo := NewDriverAssignmentRepository(db)
	scope := &AccountScope{TenantID: tenantID, HasTenantScope: true}
	from := time.Now().UTC().Add(7 * 24 * time.Hour).Truncate(time.Second)
	to := from.Add(8 * time.Hour)
	start := make(chan struct{})
	errorsChannel := make(chan error, 2)
	var group sync.WaitGroup
	for index := 0; index < 2; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			_, err := repo.Create(ctx, tenantID, actorID, DriverAssignmentCreate{DriverID: driverID, AssetID: assetID, AssignmentType: "shift", EffectiveFrom: from, EffectiveTo: &to}, scope)
			errorsChannel <- err
		}()
	}
	close(start)
	group.Wait()
	close(errorsChannel)

	successes, conflicts := 0, 0
	for err := range errorsChannel {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrAssignmentDriverTimeConflict), errors.Is(err, ErrAssignmentAssetTimeConflict):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent create error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("expected one success and one conflict, got successes=%d conflicts=%d", successes, conflicts)
	}
	var assignmentCount, auditCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM driver_asset_assignments WHERE tenant_id=$1`, tenantID).Scan(&assignmentCount); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE tenant_id=$1 AND action='assignment.created'`, tenantID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if assignmentCount != 1 || auditCount != 1 {
		t.Fatalf("concurrent conflict left inconsistent data: assignments=%d audits=%d", assignmentCount, auditCount)
	}
}

func seedAssignmentDriver(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, tenantID, orgID, driverID uuid.UUID, name, employeeNo string) {
	t.Helper()
	personID := uuid.New()
	_, err := db.ExecContext(context.Background(), `INSERT INTO persons(id,tenant_id,org_id,name,employee_no,status) VALUES($1,$2,$3,$4,$5,'active')`, personID, tenantID, orgID, name, employeeNo)
	if err != nil {
		t.Fatalf("seed assignment driver: %v", err)
	}
	if _, err = db.ExecContext(context.Background(), `INSERT INTO drivers(id,tenant_id,person_id,status) VALUES($1,$2,$3,'active')`, driverID, tenantID, personID); err != nil {
		t.Fatalf("seed assignment driver profile: %v", err)
	}
}

func seedUnassignedAssignmentDriver(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, tenantID, driverID uuid.UUID, name, employeeNo string) {
	t.Helper()
	personID := uuid.New()
	_, err := db.ExecContext(context.Background(), `INSERT INTO persons(id,tenant_id,name,employee_no,status) VALUES($1,$2,$3,$4,'active')`, personID, tenantID, name, employeeNo)
	if err != nil {
		t.Fatalf("seed unassigned assignment driver: %v", err)
	}
	if _, err = db.ExecContext(context.Background(), `INSERT INTO drivers(id,tenant_id,person_id,status) VALUES($1,$2,$3,'active')`, driverID, tenantID, personID); err != nil {
		t.Fatalf("seed unassigned assignment driver profile: %v", err)
	}
}

func seedAssignmentAsset(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, tenantID uuid.UUID, orgID *uuid.UUID, assetID uuid.UUID, code, name string) {
	t.Helper()
	_, err := db.ExecContext(context.Background(), `INSERT INTO assets(id,tenant_id,org_id,asset_type_id,name,code,status,lifecycle_status) SELECT $1,$2,$3,id,$4,$5,'active','operating' FROM asset_types WHERE code='vehicle'`, assetID, tenantID, orgID, name, code)
	if err != nil {
		t.Fatalf("seed assignment asset: %v", err)
	}
}

func timePointer(value time.Time) *time.Time { return &value }
