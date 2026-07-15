package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Driver struct {
	ID                    uuid.UUID                 `json:"id"`
	PersonID              uuid.UUID                 `json:"person_id"`
	TenantID              uuid.UUID                 `json:"tenant_id"`
	OrgID                 *uuid.UUID                `json:"org_id,omitempty"`
	OrgName               string                    `json:"org_name,omitempty"`
	Name                  string                    `json:"name"`
	Phone                 string                    `json:"phone,omitempty"`
	Email                 string                    `json:"email,omitempty"`
	EmployeeNo            string                    `json:"employee_no,omitempty"`
	PersonStatus          string                    `json:"person_status"`
	DriverStatus          string                    `json:"driver_status"`
	LicenseNo             string                    `json:"license_no,omitempty"`
	LicenseClass          string                    `json:"license_class,omitempty"`
	LicenseExpiry         *time.Time                `json:"license_expiry,omitempty"`
	LicenseStatus         string                    `json:"license_status"`
	ActiveAssignmentCount int                       `json:"active_assignment_count"`
	CurrentAssets         []DriverAssignmentSummary `json:"current_assets,omitempty"`
	CreatedAt             time.Time                 `json:"created_at"`
	UpdatedAt             time.Time                 `json:"updated_at"`
}

type DriverAssignmentSummary struct {
	AssignmentID   uuid.UUID  `json:"assignment_id"`
	AssetID        uuid.UUID  `json:"asset_id"`
	AssetCode      string     `json:"asset_code"`
	AssetName      string     `json:"asset_name"`
	AssignmentType string     `json:"assignment_type"`
	EffectiveFrom  time.Time  `json:"effective_from"`
	EffectiveTo    *time.Time `json:"effective_to,omitempty"`
}

type DriverListFilter struct {
	Page           PageRequest
	DriverID       *uuid.UUID
	Keyword        string
	OrganizationID *uuid.UUID
	Status         string
	LicenseStatus  string
	Sort           string
}

type DriverCreate struct {
	OrgID         *uuid.UUID
	Name          string
	Phone         string
	Email         string
	EmployeeNo    string
	LicenseNo     string
	LicenseClass  string
	LicenseExpiry *time.Time
}

type DriverUpdate struct {
	OrgID         *uuid.UUID
	Name          string
	Phone         string
	Email         string
	LicenseNo     string
	LicenseClass  string
	LicenseExpiry *time.Time
}

type DriverRepository interface {
	ListManagement(context.Context, uuid.UUID, DriverListFilter, *AccountScope) (*PagedResult[*Driver], error)
	GetDetail(context.Context, uuid.UUID, uuid.UUID, *AccountScope) (*Driver, error)
	Create(context.Context, uuid.UUID, uuid.UUID, DriverCreate, *AccountScope) (*Driver, error)
	Update(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, DriverUpdate, *AccountScope) (*Driver, error)
	Disable(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *AccountScope) error
	Enable(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *AccountScope) error
	Suspend(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *AccountScope) error
}

type pgDriverRepository struct{ db *sql.DB }

func NewDriverRepository(db *sql.DB) DriverRepository { return &pgDriverRepository{db: db} }

func (r *pgDriverRepository) ListManagement(ctx context.Context, tenantID uuid.UUID, filter DriverListFilter, scope *AccountScope) (*PagedResult[*Driver], error) {
	page := filter.Page.Normalize()
	where, args, err := driverListWhere(ctx, r.db, tenantID, filter, scope)
	if err != nil {
		return nil, err
	}
	order, err := driverSort(filter.Sort)
	if err != nil {
		return nil, err
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM drivers d JOIN persons p ON p.id=d.person_id AND p.tenant_id=d.tenant_id WHERE "+clause, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count drivers: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	query := fmt.Sprintf(`SELECT d.id,p.id,d.tenant_id,p.org_id,COALESCE(o.name,''),p.name,COALESCE(p.phone,''),COALESCE(p.email,''),COALESCE(p.employee_no,''),p.status,d.status,COALESCE(d.license_no,''),COALESCE(d.license_class,''),d.license_expiry,d.created_at,GREATEST(p.updated_at,d.updated_at),(SELECT COUNT(*) FROM driver_asset_assignments da WHERE da.tenant_id=d.tenant_id AND da.driver_id=d.id AND da.effective_from<=NOW() AND (da.effective_to IS NULL OR da.effective_to>NOW())) FROM drivers d JOIN persons p ON p.id=d.person_id AND p.tenant_id=d.tenant_id LEFT JOIN organizations o ON o.id=p.org_id AND o.tenant_id=p.tenant_id WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`, clause, order, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list drivers: %w", err)
	}
	defer rows.Close()
	items := make([]*Driver, 0)
	for rows.Next() {
		driver, err := scanDriver(rows, time.Now().UTC())
		if err != nil {
			return nil, err
		}
		items = append(items, driver)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*Driver]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgDriverRepository) GetDetail(ctx context.Context, tenantID, driverID uuid.UUID, scope *AccountScope) (*Driver, error) {
	where, args := driverIdentityWhere(tenantID, driverID, scope)
	query := `SELECT d.id,p.id,d.tenant_id,p.org_id,COALESCE(o.name,''),p.name,COALESCE(p.phone,''),COALESCE(p.email,''),COALESCE(p.employee_no,''),p.status,d.status,COALESCE(d.license_no,''),COALESCE(d.license_class,''),d.license_expiry,d.created_at,GREATEST(p.updated_at,d.updated_at),(SELECT COUNT(*) FROM driver_asset_assignments da WHERE da.tenant_id=d.tenant_id AND da.driver_id=d.id AND da.effective_from<=NOW() AND (da.effective_to IS NULL OR da.effective_to>NOW())) FROM drivers d JOIN persons p ON p.id=d.person_id AND p.tenant_id=d.tenant_id LEFT JOIN organizations o ON o.id=p.org_id AND o.tenant_id=p.tenant_id WHERE ` + strings.Join(where, " AND ")
	driver, err := scanDriver(r.db.QueryRowContext(ctx, query, args...), time.Now().UTC())
	if err != nil {
		return nil, driverScanError(err)
	}
	assignments, err := r.currentAssignments(ctx, tenantID, driverID, scope)
	if err != nil {
		return nil, err
	}
	driver.CurrentAssets = assignments
	return driver, nil
}

func (r *pgDriverRepository) Create(ctx context.Context, tenantID, actorID uuid.UUID, input DriverCreate, scope *AccountScope) (*Driver, error) {
	input = normalizeDriverCreate(input)
	if err := validateDriverCreate(input); err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = validateDriverOrganization(ctx, tx, tenantID, input.OrgID, scope); err != nil {
		return nil, err
	}
	personID, driverID := uuid.New(), uuid.New()
	now := time.Now().UTC()
	_, err = tx.ExecContext(ctx, `INSERT INTO persons(id,tenant_id,org_id,name,phone,email,employee_no,status,created_at,updated_at) VALUES($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''),NULLIF($7,''),'active',$8,$8)`, personID, tenantID, input.OrgID, input.Name, input.Phone, input.Email, input.EmployeeNo, now)
	if err != nil {
		return nil, driverWriteError(err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO drivers(id,tenant_id,person_id,license_no,license_class,license_expiry,status,created_at,updated_at) VALUES($1,$2,$3,NULLIF($4,''),NULLIF($5,''),$6,'active',$7,$7)`, driverID, tenantID, personID, input.LicenseNo, input.LicenseClass, input.LicenseExpiry, now)
	if err != nil {
		return nil, driverWriteError(err)
	}
	after := map[string]any{"name": input.Name, "employee_no": input.EmployeeNo, "org_id": input.OrgID, "license_no": input.LicenseNo, "license_class": input.LicenseClass, "license_expiry": input.LicenseExpiry, "driver_status": "active"}
	if err = writeAudit(ctx, tx, tenantID, actorID, "driver.created", "driver", driverID, nil, after, nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetDetail(ctx, tenantID, driverID, scope)
}

func (r *pgDriverRepository) Update(ctx context.Context, tenantID, actorID, driverID uuid.UUID, input DriverUpdate, scope *AccountScope) (*Driver, error) {
	input = normalizeDriverUpdate(input)
	if strings.TrimSpace(input.Name) == "" || len(input.Name) > 128 {
		return nil, ErrInvalidArgument
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	current, err := getDriverAudit(ctx, tx, tenantID, driverID, true)
	if err != nil {
		return nil, err
	}
	if !driverOrgVisible(current.OrgID, scope) {
		return nil, ErrNotFound
	}
	if err = validateDriverOrganization(ctx, tx, tenantID, input.OrgID, scope); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE persons SET org_id=$1,name=$2,phone=NULLIF($3,''),email=NULLIF($4,''),updated_at=NOW() WHERE tenant_id=$5 AND id=$6`, input.OrgID, input.Name, input.Phone, input.Email, tenantID, current.PersonID)
	if err != nil {
		return nil, driverWriteError(err)
	}
	_, err = tx.ExecContext(ctx, `UPDATE drivers SET license_no=NULLIF($1,''),license_class=NULLIF($2,''),license_expiry=$3,updated_at=NOW() WHERE tenant_id=$4 AND id=$5`, input.LicenseNo, input.LicenseClass, input.LicenseExpiry, tenantID, driverID)
	if err != nil {
		return nil, driverWriteError(err)
	}
	after := driverAuditMap(current)
	after["name"] = input.Name
	after["org_id"] = input.OrgID
	after["license_no"] = input.LicenseNo
	after["license_class"] = input.LicenseClass
	after["license_expiry"] = input.LicenseExpiry
	if err = writeAudit(ctx, tx, tenantID, actorID, "driver.updated", "driver", driverID, driverAuditMap(current), after, nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetDetail(ctx, tenantID, driverID, scope)
}

func (r *pgDriverRepository) Disable(ctx context.Context, tenantID, actorID, driverID uuid.UUID, scope *AccountScope) error {
	return r.changeStatus(ctx, tenantID, actorID, driverID, []string{"active", "suspended"}, "inactive", "driver.disabled", scope)
}
func (r *pgDriverRepository) Enable(ctx context.Context, tenantID, actorID, driverID uuid.UUID, scope *AccountScope) error {
	return r.changeStatus(ctx, tenantID, actorID, driverID, []string{"inactive", "suspended"}, "active", "driver.enabled", scope)
}
func (r *pgDriverRepository) Suspend(ctx context.Context, tenantID, actorID, driverID uuid.UUID, scope *AccountScope) error {
	return r.changeStatus(ctx, tenantID, actorID, driverID, []string{"active"}, "suspended", "driver.suspended", scope)
}
func (r *pgDriverRepository) changeStatus(ctx context.Context, tenantID, actorID, driverID uuid.UUID, from []string, to, action string, scope *AccountScope) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	current, err := getDriverAudit(ctx, tx, tenantID, driverID, true)
	if err != nil {
		return err
	}
	if !driverOrgVisible(current.OrgID, scope) {
		return ErrNotFound
	}
	allowed := false
	for _, status := range from {
		if current.DriverStatus == status {
			allowed = true
		}
	}
	if !allowed {
		return ErrInvalidDriverStatus
	}
	res, err := tx.ExecContext(ctx, `UPDATE drivers SET status=$1,updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, to, tenantID, driverID)
	if err != nil {
		return err
	}
	if err = checkRowsAffected(res); err != nil {
		return err
	}
	before := driverAuditMap(current)
	after := cloneMap(before)
	after["driver_status"] = to
	if err = writeAudit(ctx, tx, tenantID, actorID, action, "driver", driverID, before, after, nil); err != nil {
		return err
	}
	return tx.Commit()
}

type driverAudit struct {
	PersonID                                                uuid.UUID
	OrgID                                                   *uuid.UUID
	Name, EmployeeNo, LicenseNo, LicenseClass, DriverStatus string
	LicenseExpiry                                           *time.Time
}

func getDriverAudit(ctx context.Context, tx *sql.Tx, tenantID, driverID uuid.UUID, lock bool) (driverAudit, error) {
	query := `SELECT p.id,p.org_id,p.name,COALESCE(p.employee_no,''),COALESCE(d.license_no,''),COALESCE(d.license_class,''),d.license_expiry,d.status FROM drivers d JOIN persons p ON p.id=d.person_id AND p.tenant_id=d.tenant_id WHERE d.tenant_id=$1 AND d.id=$2`
	if lock {
		query += " FOR UPDATE OF d,p"
	}
	var value driverAudit
	if err := tx.QueryRowContext(ctx, query, tenantID, driverID).Scan(&value.PersonID, &value.OrgID, &value.Name, &value.EmployeeNo, &value.LicenseNo, &value.LicenseClass, &value.LicenseExpiry, &value.DriverStatus); err != nil {
		return value, driverScanError(err)
	}
	return value, nil
}
func driverAuditMap(v driverAudit) map[string]any {
	return map[string]any{"name": v.Name, "employee_no": v.EmployeeNo, "org_id": v.OrgID, "license_no": v.LicenseNo, "license_class": v.LicenseClass, "license_expiry": v.LicenseExpiry, "driver_status": v.DriverStatus}
}

func driverListWhere(ctx context.Context, db *sql.DB, tenantID uuid.UUID, filter DriverListFilter, scope *AccountScope) ([]string, []any, error) {
	where := []string{"d.tenant_id=$1"}
	args := []any{tenantID}
	if scope == nil || (!scope.HasTenantScope && len(scope.OrganizationIDs) == 0) {
		where = append(where, "FALSE")
		return where, args, nil
	}
	if !scope.HasTenantScope {
		args = append(args, scope.OrganizationIDs)
		where = append(where, fmt.Sprintf("p.org_id=ANY($%d)", len(args)))
	}
	if filter.DriverID != nil {
		args = append(args, *filter.DriverID)
		where = append(where, fmt.Sprintf("d.id=$%d", len(args)))
	}
	if filter.OrganizationID != nil {
		if !driverOrgVisible(filter.OrganizationID, scope) {
			return nil, nil, ErrDriverOutOfScope
		}
		args = append(args, *filter.OrganizationID)
		i := len(args)
		where = append(where, fmt.Sprintf(`p.org_id IN (SELECT child.id FROM organizations child JOIN organizations root ON root.tenant_id=child.tenant_id WHERE root.tenant_id=$1 AND root.id=$%d AND (child.path=root.path OR child.path LIKE root.path||'/%%'))`, i))
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		args = append(args, keyword)
		i := len(args)
		where = append(where, fmt.Sprintf(`(p.name ILIKE '%%'||$%d||'%%' OR COALESCE(p.employee_no,'') ILIKE '%%'||$%d||'%%' OR COALESCE(p.phone,'') ILIKE '%%'||$%d||'%%' OR COALESCE(p.email,'') ILIKE '%%'||$%d||'%%' OR COALESCE(d.license_no,'') ILIKE '%%'||$%d||'%%')`, i, i, i, i, i))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where = append(where, fmt.Sprintf("d.status=$%d", len(args)))
	}
	if filter.LicenseStatus != "" {
		condition := map[string]string{"missing": "d.license_expiry IS NULL", "expired": "d.license_expiry<CURRENT_DATE", "expiring": "d.license_expiry>=CURRENT_DATE AND d.license_expiry<=CURRENT_DATE+30", "valid": "d.license_expiry>CURRENT_DATE+30"}[filter.LicenseStatus]
		if condition == "" {
			return nil, nil, ErrInvalidArgument
		}
		where = append(where, condition)
	}
	return where, args, nil
}
func driverIdentityWhere(tenantID, driverID uuid.UUID, scope *AccountScope) ([]string, []any) {
	where := []string{"d.tenant_id=$1", "d.id=$2"}
	args := []any{tenantID, driverID}
	if scope == nil || (!scope.HasTenantScope && len(scope.OrganizationIDs) == 0) {
		where = append(where, "FALSE")
	} else if !scope.HasTenantScope {
		args = append(args, scope.OrganizationIDs)
		where = append(where, fmt.Sprintf("p.org_id=ANY($%d)", len(args)))
	}
	return where, args
}
func driverSort(value string) (string, error) {
	sorts := map[string]string{"": "p.name ASC", "name:asc": "p.name ASC", "name:desc": "p.name DESC", "employee_no:asc": "p.employee_no ASC NULLS LAST", "employee_no:desc": "p.employee_no DESC NULLS LAST", "license_expiry:asc": "d.license_expiry ASC NULLS LAST", "license_expiry:desc": "d.license_expiry DESC NULLS LAST", "created_at:asc": "d.created_at ASC", "created_at:desc": "d.created_at DESC", "updated_at:asc": "d.updated_at ASC", "updated_at:desc": "d.updated_at DESC"}
	sort, ok := sorts[value]
	if !ok {
		return "", ErrInvalidArgument
	}
	return sort, nil
}
func scanDriver(s interface{ Scan(...any) error }, now time.Time) (*Driver, error) {
	d := &Driver{}
	if err := s.Scan(&d.ID, &d.PersonID, &d.TenantID, &d.OrgID, &d.OrgName, &d.Name, &d.Phone, &d.Email, &d.EmployeeNo, &d.PersonStatus, &d.DriverStatus, &d.LicenseNo, &d.LicenseClass, &d.LicenseExpiry, &d.CreatedAt, &d.UpdatedAt, &d.ActiveAssignmentCount); err != nil {
		return nil, driverScanError(err)
	}
	d.LicenseStatus = DriverLicenseStatus(d.LicenseExpiry, now)
	return d, nil
}
func DriverLicenseStatus(expiry *time.Time, now time.Time) string {
	if expiry == nil {
		return "missing"
	}
	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	date := time.Date(expiry.UTC().Year(), expiry.UTC().Month(), expiry.UTC().Day(), 0, 0, 0, 0, time.UTC)
	if date.Before(today) {
		return "expired"
	}
	if !date.After(today.AddDate(0, 0, 30)) {
		return "expiring"
	}
	return "valid"
}
func driverScanError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
func driverWriteError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		if strings.Contains(pg.ConstraintName, "employee_no") {
			return ErrDriverEmployeeNoConflict
		}
		if strings.Contains(pg.ConstraintName, "license_no") {
			return ErrDriverLicenseNoConflict
		}
	}
	return err
}
func driverOrgVisible(orgID *uuid.UUID, scope *AccountScope) bool {
	if scope == nil {
		return false
	}
	if scope.HasTenantScope {
		return true
	}
	if orgID == nil {
		return false
	}
	return uuidSliceContains(scope.OrganizationIDs, *orgID)
}
func validateDriverOrganization(ctx context.Context, tx *sql.Tx, tenantID uuid.UUID, orgID *uuid.UUID, scope *AccountScope) error {
	if orgID == nil {
		if scope != nil && scope.HasTenantScope {
			return nil
		}
		return ErrDriverOutOfScope
	}
	if !driverOrgVisible(orgID, scope) {
		return ErrDriverOutOfScope
	}
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM organizations WHERE tenant_id=$1 AND id=$2`, tenantID, *orgID).Scan(&status); err != nil {
		return driverScanError(err)
	}
	if status != "active" {
		return ErrDriverOrganizationInactive
	}
	return nil
}
func normalizeDriverCreate(input DriverCreate) DriverCreate {
	input.Name = strings.TrimSpace(input.Name)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.EmployeeNo = strings.TrimSpace(input.EmployeeNo)
	input.LicenseNo = strings.TrimSpace(input.LicenseNo)
	input.LicenseClass = strings.ToLower(strings.TrimSpace(input.LicenseClass))
	return input
}
func normalizeDriverUpdate(input DriverUpdate) DriverUpdate {
	input.Name = strings.TrimSpace(input.Name)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.LicenseNo = strings.TrimSpace(input.LicenseNo)
	input.LicenseClass = strings.ToLower(strings.TrimSpace(input.LicenseClass))
	return input
}
func validateDriverCreate(input DriverCreate) error {
	if input.Name == "" || len(input.Name) > 128 || len(input.Phone) > 32 {
		return ErrInvalidArgument
	}
	return nil
}
func (r *pgDriverRepository) currentAssignments(ctx context.Context, tenantID, driverID uuid.UUID, scope *AccountScope) ([]DriverAssignmentSummary, error) {
	where := `da.tenant_id=$1 AND da.driver_id=$2 AND da.effective_from<=NOW() AND (da.effective_to IS NULL OR da.effective_to>NOW())`
	args := []any{tenantID, driverID}
	if scope == nil || (!scope.HasTenantScope && len(scope.OrganizationIDs) == 0) {
		return []DriverAssignmentSummary{}, nil
	}
	if !scope.HasTenantScope {
		args = append(args, scope.OrganizationIDs, scope.AssetIDs)
		where += fmt.Sprintf(" AND (a.org_id=ANY($%d) OR a.id=ANY($%d))", len(args)-1, len(args))
	}
	rows, err := r.db.QueryContext(ctx, `SELECT da.id,a.id,a.code,COALESCE(NULLIF(v.plate_no,''),a.name,a.code),da.assignment_type,da.effective_from,da.effective_to FROM driver_asset_assignments da JOIN assets a ON a.id=da.asset_id AND a.tenant_id=da.tenant_id LEFT JOIN vehicle_profiles v ON v.asset_id=a.id AND v.tenant_id=a.tenant_id WHERE `+where+` ORDER BY da.effective_from DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DriverAssignmentSummary{}
	for rows.Next() {
		var item DriverAssignmentSummary
		if err = rows.Scan(&item.AssignmentID, &item.AssetID, &item.AssetCode, &item.AssetName, &item.AssignmentType, &item.EffectiveFrom, &item.EffectiveTo); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
