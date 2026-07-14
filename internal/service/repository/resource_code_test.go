package repository

import (
	"testing"

	"github.com/google/uuid"
)

func TestGeneratedResourceCodeUsesCompactStableSuffix(t *testing.T) {
	id := uuid.MustParse("30000000-0000-0000-0000-000000000003")

	if got := generatedResourceCode("VEH", id); got != "VEH-000000000003" {
		t.Fatalf("expected compact vehicle code, got %q", got)
	}
	if got := generatedResourceCode("flt", id); got != "FLT-000000000003" {
		t.Fatalf("expected normalized fleet code, got %q", got)
	}
}
