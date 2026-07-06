package handler

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestNewGeofenceResponseIncludesDisplayCoordinateContract(t *testing.T) {
	tenantID := uuid.New()
	scopeID := uuid.New()
	geofenceID := uuid.New()

	resp := newGeofenceResponse(&repository.Geofence{
		ID:                 geofenceID,
		TenantID:           tenantID.String(),
		Name:               "上海区域",
		Type:               "polygon",
		Status:             "active",
		Geometry:           "POLYGON((121 31,121.1 31,121.1 31.1,121 31.1,121 31))",
		CoordSystem:        "wgs84",
		DisplayCoordSystem: "gcj02",
		Scopes: []*repository.GeofenceScope{
			{
				ID:                 scopeID,
				ScopeType:          "organization",
				ScopeID:            uuid.New(),
				IncludeDescendants: true,
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal geofence response: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal geofence response: %v", err)
	}
	if payload["coord_system"] != "wgs84" {
		t.Fatalf("expected coord_system wgs84, got %#v", payload["coord_system"])
	}
	if payload["display_coord_system"] != "gcj02" {
		t.Fatalf("expected display_coord_system gcj02, got %#v", payload["display_coord_system"])
	}
	if _, ok := payload["display_geometry"]; !ok {
		t.Fatal("expected display_geometry field")
	}
}
