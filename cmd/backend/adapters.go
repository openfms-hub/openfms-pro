package main

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/alert"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type authUserRepoAdapter struct {
	repos *repository.Repositories
}

func newAuthUserRepo(repos *repository.Repositories) auth.UserRepository {
	return &authUserRepoAdapter{repos: repos}
}

func (a *authUserRepoAdapter) GetByUsername(ctx context.Context, username string) (*auth.User, error) {
	u, err := a.repos.Users.GetByUsername(ctx, username)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, auth.ErrUserNotFound
		}
		return nil, err
	}
	return &auth.User{
		ID:           u.ID.String(),
		Username:     u.Username,
		PasswordHash: u.PasswordHash,
		Email:        u.Email,
		DisplayName:  u.DisplayName,
		TenantID:     u.TenantID,
		TenantUUID:   u.TenantUUID.String(),
	}, nil
}

func (a *authUserRepoAdapter) GetUserPermissions(ctx context.Context, userID string) ([]string, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return []string{}, nil
	}
	return a.repos.Roles.GetUserPermissions(ctx, uid)
}

type dbPermChecker struct {
	repos *repository.Repositories
}

func newDBPermChecker(repos *repository.Repositories) *dbPermChecker {
	return &dbPermChecker{repos: repos}
}

func (c *dbPermChecker) CheckPermission(ctx context.Context, userID string, permission string) (bool, error) {
	perms, err := c.GetPermissions(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, p := range perms {
		if p == permission || p == "system.admin" || (p == "role:write" && permission == "system.admin") {
			return true, nil
		}
	}
	return false, nil
}

func (c *dbPermChecker) GetPermissions(ctx context.Context, userID string) ([]string, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return []string{}, nil
	}
	perms, err := c.repos.Roles.GetUserPermissions(ctx, uid)
	if err != nil {
		return nil, err
	}
	return perms, nil
}

type alertRepoAdapter struct {
	repo repository.AlertRepository
}

func newAlertRepoAdapter(repo repository.AlertRepository) *alertRepoAdapter {
	return &alertRepoAdapter{repo: repo}
}

func (a *alertRepoAdapter) Create(ctx context.Context, al *alert.Alert) error {
	return a.repo.Create(ctx, &repository.Alert{
		DeviceID:  al.DeviceID,
		Type:      al.Type,
		Severity:  al.Severity,
		Detail:    al.Detail,
		Ts:        al.Timestamp,
		TenantID:  al.TenantID,
		CreatedAt: time.Now().UTC(),
	})
}
