package handler

import (
	"testing"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestUserBelongsToTenantAcceptsTenantUUID(t *testing.T) {
	tenantID := uuid.New()
	user := &repository.User{
		TenantID:   "demo-slug",
		TenantUUID: tenantID,
	}

	if !userBelongsToTenant(user, tenantID.String()) {
		t.Fatal("expected tenant UUID claim to match user tenant UUID")
	}
}

func TestUserBelongsToTenantRejectsDifferentTenant(t *testing.T) {
	user := &repository.User{
		TenantID:   "demo-slug",
		TenantUUID: uuid.New(),
	}

	if userBelongsToTenant(user, uuid.New().String()) {
		t.Fatal("expected different tenant UUID claim to be rejected")
	}
}
