package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestRoleRepositoryListReturnsEmptySlice(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New().String()

	repo := NewRoleRepository(db)
	roles, err := repo.List(ctx, tenantID)
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if roles == nil {
		t.Fatal("expected empty slice, got nil")
	}
	if len(roles) != 0 {
		t.Fatalf("expected 0 roles, got %d", len(roles))
	}
}
