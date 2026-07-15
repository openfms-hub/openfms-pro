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

type DriverAssignment struct {
	ID             uuid.UUID  `json:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	DriverID       uuid.UUID  `json:"driver_id"`
	PersonID       uuid.UUID  `json:"person_id"`
	DriverName     string     `json:"driver_name"`
	EmployeeNo     string     `json:"employee_no,omitempty"`
	DriverOrgID    *uuid.UUID `json:"driver_org_id,omitempty"`
	DriverOrgName  string     `json:"driver_org_name,omitempty"`
	AssetID        uuid.UUID  `json:"asset_id"`
	AssetCode      string     `json:"asset_code"`
	AssetName      string     `json:"asset_name"`
	AssetOrgID     *uuid.UUID `json:"asset_org_id,omitempty"`
	AssetOrgName   string     `json:"asset_org_name,omitempty"`
	AssignmentType string     `json:"assignment_type"`
	Status         string     `json:"status"`
	EffectiveFrom  time.Time  `json:"effective_from"`
	EffectiveTo    *time.Time `json:"effective_to,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type DriverAssignmentListFilter struct {
	Page           PageRequest
	DriverID       *uuid.UUID
	AssetID        *uuid.UUID
	OrganizationID *uuid.UUID
	AssignmentType string
	Status         string
	From           *time.Time
	To             *time.Time
	Sort           string
}

type DriverAssignmentCreate struct {
	DriverID       uuid.UUID
	AssetID        uuid.UUID
	AssignmentType string
	EffectiveFrom  time.Time
	EffectiveTo    *time.Time
}

type DriverAssignmentEnd struct {
	EffectiveTo *time.Time
}

type DriverAssignmentRepository interface {
	ListManagement(context.Context, uuid.UUID, DriverAssignmentListFilter, *AccountScope) (*PagedResult[*DriverAssignment], error)
	GetDetail(context.Context, uuid.UUID, uuid.UUID, *AccountScope) (*DriverAssignment, error)
	Create(context.Context, uuid.UUID, uuid.UUID, DriverAssignmentCreate, *AccountScope) (*DriverAssignment, error)
	End(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, DriverAssignmentEnd, *AccountScope) (*DriverAssignment, error)
}

type pgDriverAssignmentRepository struct{ db *sql.DB }

func NewDriverAssignmentRepository(db *sql.DB) DriverAssignmentRepository {
	return &pgDriverAssignmentRepository{db: db}
}

const driverAssignmentSelect = `
	SELECT assignment.id,
	       assignment.tenant_id,
	       driver.id,
	       person.id,
	       person.name,
	       COALESCE(person.employee_no, ''),
	       person.org_id,
	       COALESCE(driver_org.name, ''),
	       asset.id,
	       asset.code,
	       COALESCE(NULLIF(vehicle.plate_no, ''), asset.name, asset.code),
	       asset.org_id,
	       COALESCE(asset_org.name, ''),
	       assignment.assignment_type,
	       CASE
	           WHEN assignment.effective_from > NOW() THEN 'upcoming'
	           WHEN assignment.effective_to IS NULL OR assignment.effective_to > NOW() THEN 'current'
	           ELSE 'ended'
	       END,
	       assignment.effective_from,
	       assignment.effective_to,
	       assignment.created_at,
	       assignment.updated_at
	FROM driver_asset_assignments assignment
	JOIN drivers driver
	  ON driver.id = assignment.driver_id
	 AND driver.tenant_id = assignment.tenant_id
	JOIN persons person
	  ON person.id = driver.person_id
	 AND person.tenant_id = assignment.tenant_id
	JOIN assets asset
	  ON asset.id = assignment.asset_id
	 AND asset.tenant_id = assignment.tenant_id
	LEFT JOIN vehicle_profiles vehicle
	  ON vehicle.asset_id = asset.id
	 AND vehicle.tenant_id = asset.tenant_id
	LEFT JOIN organizations driver_org
	  ON driver_org.id = person.org_id
	 AND driver_org.tenant_id = assignment.tenant_id
	LEFT JOIN organizations asset_org
	  ON asset_org.id = asset.org_id
	 AND asset_org.tenant_id = assignment.tenant_id`

const driverAssignmentCountFrom = `
	FROM driver_asset_assignments assignment
	JOIN drivers driver
	  ON driver.id = assignment.driver_id
	 AND driver.tenant_id = assignment.tenant_id
	JOIN persons person
	  ON person.id = driver.person_id
	 AND person.tenant_id = assignment.tenant_id
	JOIN assets asset
	  ON asset.id = assignment.asset_id
	 AND asset.tenant_id = assignment.tenant_id`

func (r *pgDriverAssignmentRepository) ListManagement(ctx context.Context, tenantID uuid.UUID, filter DriverAssignmentListFilter, scope *AccountScope) (*PagedResult[*DriverAssignment], error) {
	page := filter.Page.Normalize()
	where, args, err := driverAssignmentWhere(tenantID, filter, scope)
	if err != nil {
		return nil, err
	}
	order, err := driverAssignmentSort(filter.Sort)
	if err != nil {
		return nil, err
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) "+driverAssignmentCountFrom+" WHERE "+clause, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count driver assignments: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	query := fmt.Sprintf("%s WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d", driverAssignmentSelect, clause, order, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list driver assignments: %w", err)
	}
	defer rows.Close()
	items := make([]*DriverAssignment, 0)
	for rows.Next() {
		item, err := scanDriverAssignment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*DriverAssignment]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgDriverAssignmentRepository) GetDetail(ctx context.Context, tenantID, assignmentID uuid.UUID, scope *AccountScope) (*DriverAssignment, error) {
	where, args := driverAssignmentIdentityWhere(tenantID, assignmentID, scope)
	item, err := scanDriverAssignment(r.db.QueryRowContext(ctx, driverAssignmentSelect+" WHERE "+strings.Join(where, " AND "), args...))
	if err != nil {
		return nil, assignmentScanError(err)
	}
	return item, nil
}

func (r *pgDriverAssignmentRepository) Create(ctx context.Context, tenantID, actorID uuid.UUID, input DriverAssignmentCreate, scope *AccountScope) (*DriverAssignment, error) {
	input.AssignmentType = strings.ToLower(strings.TrimSpace(input.AssignmentType))
	if err := validateDriverAssignmentCreate(input); err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	driver, err := getAssignmentDriver(ctx, tx, tenantID, input.DriverID, true)
	if err != nil {
		return nil, err
	}
	asset, err := getAssignmentAsset(ctx, tx, tenantID, input.AssetID, true)
	if err != nil {
		return nil, err
	}
	if !assignmentResourcesVisible(driver.OrgID, asset.ID, asset.OrgID, scope) {
		return nil, ErrAssignmentOutOfScope
	}
	if driver.PersonStatus != "active" || driver.DriverStatus != "active" {
		return nil, ErrAssignmentDriverInactive
	}
	if asset.Status != "active" || asset.LifecycleStatus == "retired" {
		return nil, ErrAssignmentAssetInactive
	}
	assignmentID := uuid.New()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO driver_asset_assignments(
			id, tenant_id, driver_id, asset_id, assignment_type,
			effective_from, effective_to, created_at, updated_at
		) VALUES($1,$2,$3,$4,$5,$6,$7,NOW(),NOW())`,
		assignmentID, tenantID, input.DriverID, input.AssetID, input.AssignmentType,
		input.EffectiveFrom.UTC(), input.EffectiveTo,
	)
	if err != nil {
		return nil, assignmentWriteError(err)
	}
	after := assignmentAuditMap(input.DriverID, input.AssetID, input.AssignmentType, input.EffectiveFrom, input.EffectiveTo)
	if err := writeAudit(ctx, tx, tenantID, actorID, "assignment.created", "driver_asset_assignment", assignmentID, nil, after, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetDetail(ctx, tenantID, assignmentID, scope)
}

func (r *pgDriverAssignmentRepository) End(ctx context.Context, tenantID, actorID, assignmentID uuid.UUID, input DriverAssignmentEnd, scope *AccountScope) (*DriverAssignment, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	current, err := getAssignmentAudit(ctx, tx, tenantID, assignmentID, true)
	if err != nil {
		return nil, err
	}
	if !assignmentResourcesVisible(current.DriverOrgID, current.AssetID, current.AssetOrgID, scope) {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	if current.EffectiveTo != nil && !current.EffectiveTo.After(now) {
		return nil, ErrAssignmentAlreadyEnded
	}
	effectiveTo := now
	if input.EffectiveTo != nil {
		effectiveTo = input.EffectiveTo.UTC()
	}
	if !effectiveTo.After(current.EffectiveFrom) {
		return nil, ErrInvalidAssignmentTime
	}
	if current.EffectiveTo != nil && !effectiveTo.Before(*current.EffectiveTo) {
		return nil, ErrInvalidAssignmentTime
	}
	_, err = tx.ExecContext(ctx, `UPDATE driver_asset_assignments SET effective_to=$1,updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, effectiveTo, tenantID, assignmentID)
	if err != nil {
		return nil, assignmentWriteError(err)
	}
	before := assignmentAuditMap(current.DriverID, current.AssetID, current.AssignmentType, current.EffectiveFrom, current.EffectiveTo)
	after := assignmentAuditMap(current.DriverID, current.AssetID, current.AssignmentType, current.EffectiveFrom, &effectiveTo)
	if err := writeAudit(ctx, tx, tenantID, actorID, "assignment.ended", "driver_asset_assignment", assignmentID, before, after, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetDetail(ctx, tenantID, assignmentID, scope)
}

func driverAssignmentWhere(tenantID uuid.UUID, filter DriverAssignmentListFilter, scope *AccountScope) ([]string, []any, error) {
	where := []string{"assignment.tenant_id=$1"}
	args := []any{tenantID}
	if scope == nil || !scope.HasBusinessScope() {
		return append(where, "FALSE"), args, nil
	}
	if !scope.HasTenantScope {
		args = append(args, scope.OrganizationIDs, scope.AssetIDs)
		where = append(where,
			fmt.Sprintf("person.org_id=ANY($%d)", len(args)-1),
			fmt.Sprintf("(asset.org_id=ANY($%d) OR asset.id=ANY($%d))", len(args)-1, len(args)),
		)
	}
	if filter.DriverID != nil {
		args = append(args, *filter.DriverID)
		where = append(where, fmt.Sprintf("assignment.driver_id=$%d", len(args)))
	}
	if filter.AssetID != nil {
		args = append(args, *filter.AssetID)
		where = append(where, fmt.Sprintf("assignment.asset_id=$%d", len(args)))
	}
	if filter.OrganizationID != nil {
		if !scope.CanUseOrganizationFilter(filter.OrganizationID) {
			return nil, nil, ErrAssignmentOutOfScope
		}
		args = append(args, *filter.OrganizationID)
		index := len(args)
		subtree := fmt.Sprintf(`SELECT child.id FROM organizations child JOIN organizations root ON root.tenant_id=child.tenant_id WHERE root.tenant_id=$1 AND root.id=$%d AND (child.path=root.path OR child.path LIKE root.path||'/%%')`, index)
		where = append(where, "person.org_id IN ("+subtree+")", "asset.org_id IN ("+subtree+")")
	}
	if filter.AssignmentType != "" {
		if !validAssignmentType(filter.AssignmentType) {
			return nil, nil, ErrInvalidAssignmentType
		}
		args = append(args, filter.AssignmentType)
		where = append(where, fmt.Sprintf("assignment.assignment_type=$%d", len(args)))
	}
	switch filter.Status {
	case "":
	case "current":
		where = append(where, "assignment.effective_from<=NOW()", "(assignment.effective_to IS NULL OR assignment.effective_to>NOW())")
	case "upcoming":
		where = append(where, "assignment.effective_from>NOW()")
	case "ended":
		where = append(where, "assignment.effective_to IS NOT NULL", "assignment.effective_to<=NOW()")
	default:
		return nil, nil, ErrInvalidArgument
	}
	if (filter.From == nil) != (filter.To == nil) {
		return nil, nil, ErrInvalidAssignmentTime
	}
	if filter.From != nil {
		if !filter.To.After(*filter.From) {
			return nil, nil, ErrInvalidAssignmentTime
		}
		args = append(args, filter.To.UTC(), filter.From.UTC())
		where = append(where,
			fmt.Sprintf("assignment.effective_from<$%d", len(args)-1),
			fmt.Sprintf("(assignment.effective_to IS NULL OR assignment.effective_to>$%d)", len(args)),
		)
	}
	return where, args, nil
}

func driverAssignmentIdentityWhere(tenantID, assignmentID uuid.UUID, scope *AccountScope) ([]string, []any) {
	where := []string{"assignment.tenant_id=$1", "assignment.id=$2"}
	args := []any{tenantID, assignmentID}
	if scope == nil || !scope.HasBusinessScope() {
		return append(where, "FALSE"), args
	}
	if !scope.HasTenantScope {
		args = append(args, scope.OrganizationIDs, scope.AssetIDs)
		where = append(where,
			fmt.Sprintf("person.org_id=ANY($%d)", len(args)-1),
			fmt.Sprintf("(asset.org_id=ANY($%d) OR asset.id=ANY($%d))", len(args)-1, len(args)),
		)
	}
	return where, args
}

func driverAssignmentSort(value string) (string, error) {
	sorts := map[string]string{
		"":                    "assignment.effective_from DESC",
		"effective_from:asc":  "assignment.effective_from ASC",
		"effective_from:desc": "assignment.effective_from DESC",
		"effective_to:asc":    "assignment.effective_to ASC NULLS LAST",
		"effective_to:desc":   "assignment.effective_to DESC NULLS FIRST",
		"created_at:asc":      "assignment.created_at ASC",
		"created_at:desc":     "assignment.created_at DESC",
		"updated_at:asc":      "assignment.updated_at ASC",
		"updated_at:desc":     "assignment.updated_at DESC",
	}
	order, ok := sorts[value]
	if !ok {
		return "", ErrInvalidArgument
	}
	return order, nil
}

type assignmentDriverState struct {
	ID, PersonID               uuid.UUID
	OrgID                      *uuid.UUID
	PersonStatus, DriverStatus string
}

func getAssignmentDriver(ctx context.Context, tx *sql.Tx, tenantID, driverID uuid.UUID, lock bool) (assignmentDriverState, error) {
	query := `SELECT driver.id,person.id,person.org_id,person.status,driver.status FROM drivers driver JOIN persons person ON person.id=driver.person_id AND person.tenant_id=driver.tenant_id WHERE driver.tenant_id=$1 AND driver.id=$2`
	if lock {
		query += " FOR UPDATE OF driver,person"
	}
	var state assignmentDriverState
	if err := tx.QueryRowContext(ctx, query, tenantID, driverID).Scan(&state.ID, &state.PersonID, &state.OrgID, &state.PersonStatus, &state.DriverStatus); err != nil {
		return state, assignmentScanError(err)
	}
	return state, nil
}

type assignmentAssetState struct {
	ID                      uuid.UUID
	OrgID                   *uuid.UUID
	Status, LifecycleStatus string
}

func getAssignmentAsset(ctx context.Context, tx *sql.Tx, tenantID, assetID uuid.UUID, lock bool) (assignmentAssetState, error) {
	query := `SELECT id,org_id,status,lifecycle_status FROM assets WHERE tenant_id=$1 AND id=$2`
	if lock {
		query += " FOR UPDATE"
	}
	var state assignmentAssetState
	if err := tx.QueryRowContext(ctx, query, tenantID, assetID).Scan(&state.ID, &state.OrgID, &state.Status, &state.LifecycleStatus); err != nil {
		return state, assignmentScanError(err)
	}
	return state, nil
}

type assignmentAudit struct {
	DriverID       uuid.UUID
	DriverOrgID    *uuid.UUID
	AssetID        uuid.UUID
	AssetOrgID     *uuid.UUID
	AssignmentType string
	EffectiveFrom  time.Time
	EffectiveTo    *time.Time
}

func getAssignmentAudit(ctx context.Context, tx *sql.Tx, tenantID, assignmentID uuid.UUID, lock bool) (assignmentAudit, error) {
	query := `SELECT assignment.driver_id,person.org_id,assignment.asset_id,asset.org_id,assignment.assignment_type,assignment.effective_from,assignment.effective_to FROM driver_asset_assignments assignment JOIN drivers driver ON driver.id=assignment.driver_id AND driver.tenant_id=assignment.tenant_id JOIN persons person ON person.id=driver.person_id AND person.tenant_id=assignment.tenant_id JOIN assets asset ON asset.id=assignment.asset_id AND asset.tenant_id=assignment.tenant_id WHERE assignment.tenant_id=$1 AND assignment.id=$2`
	if lock {
		query += " FOR UPDATE OF assignment,driver,person,asset"
	}
	var value assignmentAudit
	if err := tx.QueryRowContext(ctx, query, tenantID, assignmentID).Scan(&value.DriverID, &value.DriverOrgID, &value.AssetID, &value.AssetOrgID, &value.AssignmentType, &value.EffectiveFrom, &value.EffectiveTo); err != nil {
		return value, assignmentScanError(err)
	}
	return value, nil
}

func scanDriverAssignment(scanner interface{ Scan(...any) error }) (*DriverAssignment, error) {
	item := &DriverAssignment{}
	if err := scanner.Scan(
		&item.ID, &item.TenantID, &item.DriverID, &item.PersonID, &item.DriverName,
		&item.EmployeeNo, &item.DriverOrgID, &item.DriverOrgName,
		&item.AssetID, &item.AssetCode, &item.AssetName, &item.AssetOrgID, &item.AssetOrgName,
		&item.AssignmentType, &item.Status, &item.EffectiveFrom, &item.EffectiveTo,
		&item.CreatedAt, &item.UpdatedAt,
	); err != nil {
		return nil, assignmentScanError(err)
	}
	return item, nil
}

func validateDriverAssignmentCreate(input DriverAssignmentCreate) error {
	if input.DriverID == uuid.Nil || input.AssetID == uuid.Nil || !validAssignmentType(input.AssignmentType) || input.EffectiveFrom.IsZero() {
		if !validAssignmentType(input.AssignmentType) {
			return ErrInvalidAssignmentType
		}
		return ErrInvalidArgument
	}
	if input.EffectiveTo != nil && !input.EffectiveTo.After(input.EffectiveFrom) {
		return ErrInvalidAssignmentTime
	}
	return nil
}

func validAssignmentType(value string) bool {
	return value == "primary" || value == "temporary" || value == "shift"
}

func assignmentResourcesVisible(driverOrgID *uuid.UUID, assetID uuid.UUID, assetOrgID *uuid.UUID, scope *AccountScope) bool {
	return driverOrgVisible(driverOrgID, scope) && scope.CanSeeAsset(&assetID, assetOrgID)
}

func assignmentAuditMap(driverID, assetID uuid.UUID, assignmentType string, effectiveFrom time.Time, effectiveTo *time.Time) map[string]any {
	return map[string]any{
		"driver_id": driverID, "asset_id": assetID, "assignment_type": assignmentType,
		"effective_from": effectiveFrom, "effective_to": effectiveTo,
	}
}

func assignmentScanError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func assignmentWriteError(err error) error {
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23P01" {
		switch pgError.ConstraintName {
		case "driver_assignments_no_driver_overlap":
			return ErrAssignmentDriverTimeConflict
		case "driver_assignments_no_asset_overlap":
			return ErrAssignmentAssetTimeConflict
		}
	}
	return err
}
