package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Username     string
	PasswordHash string
	Email        string
	DisplayName  string
	TenantID     string
	TenantUUID   uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	List(ctx context.Context, tenantID string) ([]*User, error)
	Update(ctx context.Context, u *User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type pgUserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &pgUserRepository{db: db}
}

func (r *pgUserRepository) Create(ctx context.Context, u *User) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	if u.TenantID == "" {
		u.TenantID = "default"
	}
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, username, password_hash, email, display_name, tenant_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		u.ID, u.Username, u.PasswordHash, u.Email, u.DisplayName, u.TenantID, u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *pgUserRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
	u, err := r.scanUser(ctx, `
		SELECT
			account.id,
			account.username,
			account.password_hash,
			COALESCE(account.email, ''),
			COALESCE(account.display_name, ''),
			tenant.slug,
			account.tenant_id,
			account.created_at,
			account.updated_at
		FROM accounts account
		JOIN tenants tenant ON tenant.id = account.tenant_id
		WHERE account.username = $1
		  AND account.status = 'active'`, username)
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	return u, nil
}

func (r *pgUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	u, err := r.scanUser(ctx, `
		SELECT
			account.id,
			account.username,
			account.password_hash,
			COALESCE(account.email, ''),
			COALESCE(account.display_name, ''),
			tenant.slug,
			account.tenant_id,
			account.created_at,
			account.updated_at
		FROM accounts account
		JOIN tenants tenant ON tenant.id = account.tenant_id
		WHERE account.id = $1
		  AND account.status = 'active'`, id)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return u, nil
}

func (r *pgUserRepository) List(ctx context.Context, tenantID string) ([]*User, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			account.id,
			account.username,
			account.password_hash,
			COALESCE(account.email, ''),
			COALESCE(account.display_name, ''),
			tenant.slug,
			account.tenant_id,
			account.created_at,
			account.updated_at
		FROM accounts account
		JOIN tenants tenant ON tenant.id = account.tenant_id
		WHERE tenant.slug = $1 OR account.tenant_id::text = $1
		ORDER BY account.created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *pgUserRepository) Update(ctx context.Context, u *User) error {
	u.UpdatedAt = time.Now().UTC()
	res, err := r.db.ExecContext(ctx, `
		UPDATE users SET username = $1, password_hash = $2, email = $3, display_name = $4, tenant_id = $5, updated_at = $6
		WHERE id = $7`,
		u.Username, u.PasswordHash, u.Email, u.DisplayName, u.TenantID, u.UpdatedAt, u.ID,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgUserRepository) scanUser(ctx context.Context, query string, args ...any) (*User, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanUserRow(row)
}

func scanUserRow(scanner interface {
	Scan(dest ...any) error
}) (*User, error) {
	var u User
	err := scanner.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Email, &u.DisplayName, &u.TenantID, &u.TenantUUID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}
