package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Geofence struct {
	ID                 uuid.UUID
	TenantUUID         uuid.UUID
	OrgID              *uuid.UUID
	Name               string
	Type               string
	Geometry           string
	CoordSystem        string
	DisplayGeometry    *string
	DisplayCoordSystem string
	RadiusMeters       *float64
	Status             string
	TenantID           string
	Scopes             []*GeofenceScope
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type GeofenceScope struct {
	ID                 uuid.UUID
	TenantID           uuid.UUID
	GeofenceID         uuid.UUID
	ScopeType          string
	ScopeID            uuid.UUID
	IncludeDescendants bool
}

type GeofenceListFilter struct {
	Keyword string
	Status  string
	Type    string
	Sort    string
	Page    PageRequest
}

type GeofenceRepository interface {
	Create(ctx context.Context, g *Geofence) error
	GetByID(ctx context.Context, id uuid.UUID) (*Geofence, error)
	List(ctx context.Context, tenantID string) ([]*Geofence, error)
	ListGeofencesWorkspace(ctx context.Context, tenantID string, filter GeofenceListFilter) (*PagedResult[*Geofence], error)
	Update(ctx context.Context, g *Geofence) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type pgGeofenceRepository struct {
	db *sql.DB
}

func NewGeofenceRepository(db *sql.DB) GeofenceRepository {
	return &pgGeofenceRepository{db: db}
}

func (r *pgGeofenceRepository) Create(ctx context.Context, g *Geofence) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	tenantID, err := r.resolveGeofenceTenantID(ctx, g.TenantID)
	if err != nil {
		return err
	}
	if g.Type == "" {
		g.Type = "polygon"
	}
	if g.Status == "" {
		g.Status = "active"
	}
	now := time.Now().UTC()
	g.CreatedAt = now
	g.UpdatedAt = now

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO geofences (id, tenant_id, org_id, name, type, geometry, radius_meters, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, ST_GeomFromText($6, 4326), $7, $8, $9, $10)`,
		g.ID, tenantID, g.OrgID, g.Name, g.Type, g.Geometry, g.RadiusMeters, g.Status, g.CreatedAt, g.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert geofence: %w", err)
	}
	g.TenantUUID = tenantID
	g.TenantID = tenantID.String()
	g.CoordSystem = "wgs84"
	g.DisplayCoordSystem = "gcj02"
	return nil
}

func (r *pgGeofenceRepository) GetByID(ctx context.Context, id uuid.UUID) (*Geofence, error) {
	g, err := r.scanGeofence(ctx, geofenceSelect()+` WHERE geofence.id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get geofence by id: %w", err)
	}
	if err := r.loadGeofenceScopes(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

func (r *pgGeofenceRepository) List(ctx context.Context, tenantID string) ([]*Geofence, error) {
	resolvedTenantID, err := r.resolveGeofenceTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, geofenceSelect()+`
		WHERE geofence.tenant_id = $1
		ORDER BY geofence.created_at DESC`, resolvedTenantID)
	if err != nil {
		return nil, fmt.Errorf("list geofences: %w", err)
	}
	defer rows.Close()

	var geofences []*Geofence
	for rows.Next() {
		g, err := scanGeofenceRow(rows)
		if err != nil {
			return nil, err
		}
		geofences = append(geofences, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, geofence := range geofences {
		if err := r.loadGeofenceScopes(ctx, geofence); err != nil {
			return nil, err
		}
	}
	return geofences, nil
}

func (r *pgGeofenceRepository) ListGeofencesWorkspace(ctx context.Context, tenantID string, filter GeofenceListFilter) (*PagedResult[*Geofence], error) {
	resolvedTenantID, err := r.resolveGeofenceTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	page := filter.Page.Normalize()
	where, args := buildGeofenceListWhere(resolvedTenantID, filter)
	sortExpr, err := geofenceListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM geofences geofence `+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count workspace geofences: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	rows, err := r.db.QueryContext(ctx, geofenceSelect()+where+` ORDER BY `+sortExpr+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace geofences: %w", err)
	}
	defer rows.Close()

	items := []*Geofence{}
	for rows.Next() {
		geofence, err := scanGeofenceRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, geofence)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, geofence := range items {
		if err := r.loadGeofenceScopes(ctx, geofence); err != nil {
			return nil, err
		}
	}
	return &PagedResult[*Geofence]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgGeofenceRepository) Update(ctx context.Context, g *Geofence) error {
	tenantID, err := r.resolveGeofenceTenantID(ctx, g.TenantID)
	if err != nil {
		return err
	}
	if g.Type == "" {
		g.Type = "polygon"
	}
	if g.Status == "" {
		g.Status = "active"
	}
	g.UpdatedAt = time.Now().UTC()
	res, err := r.db.ExecContext(ctx, `
		UPDATE geofences
		SET org_id = $1,
		    name = $2,
		    type = $3,
		    geometry = ST_GeomFromText($4, 4326),
		    radius_meters = $5,
		    status = $6,
		    updated_at = $7
		WHERE id = $8 AND tenant_id = $9`,
		g.OrgID, g.Name, g.Type, g.Geometry, g.RadiusMeters, g.Status, g.UpdatedAt, g.ID, tenantID,
	)
	if err != nil {
		return fmt.Errorf("update geofence: %w", err)
	}
	return checkRowsAffected(res)
}

func buildGeofenceListWhere(tenantID uuid.UUID, filter GeofenceListFilter) (string, []any) {
	args := []any{tenantID}
	conditions := []string{`geofence.tenant_id = $1`}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(filter.Keyword))+"%")
		conditions = append(conditions, fmt.Sprintf(`LOWER(geofence.name) LIKE $%d`, len(args)))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf(`geofence.status = $%d`, len(args)))
	}
	if filter.Type != "" {
		args = append(args, filter.Type)
		conditions = append(conditions, fmt.Sprintf(`geofence.type = $%d`, len(args)))
	}
	return ` WHERE ` + strings.Join(conditions, ` AND `), args
}

func geofenceListSortExpression(sort string) (string, error) {
	switch sort {
	case "", "created_at:desc":
		return "geofence.created_at DESC", nil
	case "created_at:asc":
		return "geofence.created_at ASC", nil
	case "updated_at:desc":
		return "geofence.updated_at DESC, geofence.created_at DESC", nil
	case "name:asc":
		return "geofence.name ASC", nil
	case "name:desc":
		return "geofence.name DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}

func (r *pgGeofenceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM geofences WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete geofence: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgGeofenceRepository) scanGeofence(ctx context.Context, query string, args ...any) (*Geofence, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanGeofenceRow(row)
}

func scanGeofenceRow(scanner interface {
	Scan(dest ...any) error
}) (*Geofence, error) {
	var g Geofence
	err := scanner.Scan(
		&g.ID,
		&g.TenantUUID,
		&g.OrgID,
		&g.Name,
		&g.Type,
		&g.Geometry,
		&g.RadiusMeters,
		&g.Status,
		&g.CreatedAt,
		&g.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	g.TenantID = g.TenantUUID.String()
	g.CoordSystem = "wgs84"
	g.DisplayCoordSystem = "gcj02"
	return &g, nil
}

func geofenceSelect() string {
	return `
		SELECT
			geofence.id,
			geofence.tenant_id,
			geofence.org_id,
			geofence.name,
			geofence.type,
			ST_AsText(geofence.geometry),
			geofence.radius_meters,
			geofence.status,
			geofence.created_at,
			geofence.updated_at
		FROM geofences geofence`
}

func (r *pgGeofenceRepository) loadGeofenceScopes(ctx context.Context, geofence *Geofence) error {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, geofence_id, scope_type, scope_id, include_descendants
		FROM geofence_scopes
		WHERE tenant_id = $1 AND geofence_id = $2
		ORDER BY created_at ASC`, geofence.TenantUUID, geofence.ID)
	if err != nil {
		return fmt.Errorf("list geofence scopes: %w", err)
	}
	defer rows.Close()

	var scopes []*GeofenceScope
	for rows.Next() {
		var scope GeofenceScope
		if err := rows.Scan(
			&scope.ID,
			&scope.TenantID,
			&scope.GeofenceID,
			&scope.ScopeType,
			&scope.ScopeID,
			&scope.IncludeDescendants,
		); err != nil {
			return err
		}
		scopes = append(scopes, &scope)
	}
	geofence.Scopes = scopes
	return rows.Err()
}

func (r *pgGeofenceRepository) resolveGeofenceTenantID(ctx context.Context, tenantID string) (uuid.UUID, error) {
	if tenantID == "" {
		tenantID = "default"
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(r.db).GetBySlug(ctx, tenantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve geofence tenant: %w", err)
	}
	return tenant.ID, nil
}
