package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestTenantRepositoryGetBySlug(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	slug := "repo-test-" + tenantID.String()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status, default_locale, default_timezone)
		VALUES ($1, $2, $3, 'active', 'zh-CN', 'Asia/Shanghai')
		ON CONFLICT (slug) DO UPDATE
		SET name = EXCLUDED.name,
		    status = EXCLUDED.status,
		    default_locale = EXCLUDED.default_locale,
		    default_timezone = EXCLUDED.default_timezone`,
		tenantID, slug, "Repository Test Tenant",
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	repo := NewTenantRepository(db)
	tenant, err := repo.GetBySlug(ctx, slug)
	if err != nil {
		t.Fatalf("GetBySlug returned error: %v", err)
	}

	if tenant.ID != tenantID {
		t.Fatalf("expected tenant id %s, got %s", tenantID, tenant.ID)
	}
	if tenant.Slug != slug {
		t.Fatalf("expected slug %s, got %q", slug, tenant.Slug)
	}
	if tenant.DefaultLocale != "zh-CN" {
		t.Fatalf("expected zh-CN locale, got %q", tenant.DefaultLocale)
	}
}

func TestTenantRepositoryMissingSlugReturnsNotFound(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	repo := NewTenantRepository(db)
	_, err := repo.GetBySlug(ctx, "missing-tenant")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
