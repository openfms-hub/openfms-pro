package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// User is the legacy API/auth view of Account. New management code uses Account.
type User struct {
	ID           uuid.UUID
	Username     string
	PasswordHash string
	Email        string
	DisplayName  string
	TenantID     string
	TenantUUID   uuid.UUID
	Status       string
	AuthVersion  int
	LastLoginAt  *time.Time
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

type accountUserAdapter struct {
	db       *sql.DB
	accounts AccountRepository
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &accountUserAdapter{db: db, accounts: NewAccountRepository(db)}
}

func (r *accountUserAdapter) Create(ctx context.Context, u *User) error {
	tenantID, err := resolveAccountTenantID(ctx, r.db, u.TenantID)
	if err != nil {
		return err
	}
	a := &Account{ID: u.ID, TenantID: tenantID, Username: u.Username, PasswordHash: u.PasswordHash, Email: u.Email, DisplayName: u.DisplayName}
	if err := r.accounts.CreateAccount(ctx, uuid.Nil, a); err != nil {
		return err
	}
	copyAccountToUser(a, u)
	return nil
}

func (r *accountUserAdapter) GetByUsername(ctx context.Context, username string) (*User, error) {
	a, err := r.accounts.GetAuthStateByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if a.Status != "active" {
		return nil, ErrNotFound
	}
	return userFromAccount(a), nil
}
func (r *accountUserAdapter) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	a, err := r.accounts.GetAuthStateByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a.Status != "active" {
		return nil, ErrNotFound
	}
	return userFromAccount(a), nil
}

func (r *accountUserAdapter) List(ctx context.Context, tenant string) ([]*User, error) {
	tenantID, err := resolveAccountTenantID(ctx, r.db, tenant)
	if err != nil {
		return nil, err
	}
	result, err := r.accounts.ListManagement(ctx, tenantID, AccountListFilter{Page: PageRequest{Page: 1, PageSize: MaxPageSize}})
	if err != nil {
		return nil, err
	}
	users := make([]*User, 0, len(result.Items))
	for _, a := range result.Items {
		users = append(users, userFromAccount(a))
	}
	return users, nil
}

func (r *accountUserAdapter) Update(ctx context.Context, u *User) error {
	current, err := r.accounts.GetAuthStateByID(ctx, u.ID)
	if err != nil {
		return err
	}
	if current.Username != u.Username {
		return ErrInvalidArgument
	}
	_, err = r.accounts.UpdateProfile(ctx, current.TenantID, uuid.Nil, u.ID, AccountProfileUpdate{DisplayName: u.DisplayName, Email: u.Email})
	if err != nil {
		return err
	}
	if u.PasswordHash != "" && u.PasswordHash != current.PasswordHash {
		return r.accounts.ResetPassword(ctx, current.TenantID, uuid.Nil, u.ID, u.PasswordHash)
	}
	return nil
}
func (r *accountUserAdapter) Delete(ctx context.Context, id uuid.UUID) error {
	a, err := r.accounts.GetAuthStateByID(ctx, id)
	if err != nil {
		return err
	}
	return r.accounts.Disable(ctx, a.TenantID, uuid.Nil, id)
}

func resolveAccountTenantID(ctx context.Context, db *sql.DB, value string) (uuid.UUID, error) {
	if value == "" {
		value = "default"
	}
	if parsed, err := uuid.Parse(value); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(db).GetBySlug(ctx, value)
	if err != nil {
		return uuid.Nil, err
	}
	return tenant.ID, nil
}
func userFromAccount(a *Account) *User { u := &User{}; copyAccountToUser(a, u); return u }
func copyAccountToUser(a *Account, u *User) {
	u.ID = a.ID
	u.Username = a.Username
	u.PasswordHash = a.PasswordHash
	u.Email = a.Email
	u.DisplayName = a.DisplayName
	u.TenantID = a.TenantSlug
	if u.TenantID == "" {
		u.TenantID = a.TenantID.String()
	}
	u.TenantUUID = a.TenantID
	u.Status = a.Status
	u.AuthVersion = a.AuthVersion
	u.LastLoginAt = a.LastLoginAt
	u.CreatedAt = a.CreatedAt
	u.UpdatedAt = a.UpdatedAt
}
