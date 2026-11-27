package alert_test

import (
	"context"
	"errors"
	"testing"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/service/alert"
)

// ---------------------------------------------------------------------------
// mockGeofenceRepo
// ---------------------------------------------------------------------------

type mockGeofenceRepo struct {
	checkFn func(ctx context.Context, tenantID string, lat, lng float64) ([]alert.Geofence, error)
}

func (m *mockGeofenceRepo) CheckPoint(ctx context.Context, tenantID string, lat, lng float64) ([]alert.Geofence, error) {
	return m.checkFn(ctx, tenantID, lat, lng)
}

// ---------------------------------------------------------------------------
// Helper: quick telemetry constructor
// ---------------------------------------------------------------------------

func tele(deviceID string, lat, lng, speed float64) *protocol.NormalizedTelemetry {
	return &protocol.NormalizedTelemetry{
		DeviceID:  deviceID,
		Latitude:  lat,
		Longitude: lng,
		Speed:     speed,
	}
}

// ===========================================================================
// OverspeedRule
// ===========================================================================

func TestOverspeedRule_BelowThreshold(t *testing.T) {
	rule := alert.NewOverspeedRule(120)
	tel := tele("d1", 0, 0, 100)

	a, ok := rule.Evaluate(context.Background(), tel)
	if ok {
		t.Errorf("expected no alert, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

func TestOverspeedRule_AboveThreshold(t *testing.T) {
	rule := alert.NewOverspeedRule(120)
	tel := tele("d1", 0, 0, 150)

	a, ok := rule.Evaluate(context.Background(), tel)
	if !ok {
		t.Fatal("expected alert, got none")
	}
	if a == nil {
		t.Fatal("expected non-nil alert")
	}
	if a.Type != alert.AlertOverspeed {
		t.Errorf("expected type %q, got %q", alert.AlertOverspeed, a.Type)
	}
	if a.Severity != alert.SeverityWarning {
		t.Errorf("expected severity %q, got %q", alert.SeverityWarning, a.Severity)
	}
	wantDetail := "Speed 150.0 exceeds threshold 120.0"
	if a.Detail != wantDetail {
		t.Errorf("expected detail %q, got %q", wantDetail, a.Detail)
	}
}

func TestOverspeedRule_ExactlyAtThreshold(t *testing.T) {
	rule := alert.NewOverspeedRule(120)
	tel := tele("d1", 0, 0, 120)

	a, ok := rule.Evaluate(context.Background(), tel)
	if ok {
		t.Errorf("expected no alert at exact threshold, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

func TestOverspeedRule_ZeroSpeed(t *testing.T) {
	rule := alert.NewOverspeedRule(120)
	tel := tele("d1", 0, 0, 0)

	a, ok := rule.Evaluate(context.Background(), tel)
	if ok {
		t.Errorf("expected no alert at zero speed, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

// ===========================================================================
// GeofenceRule
// ===========================================================================

func TestGeofenceRule_FirstTelemetryNoAlert(t *testing.T) {
	repo := &mockGeofenceRepo{
		checkFn: func(_ context.Context, tenantID string, lat, lng float64) ([]alert.Geofence, error) {
			return []alert.Geofence{
				{ID: "fence-1", Name: "Warehouse A"},
			}, nil
		},
	}
	rule := alert.NewGeofenceRule(repo)
	tel := tele("d1", 10.0, 20.0, 0)

	a, ok := rule.Evaluate(context.Background(), tel)
	if ok {
		t.Errorf("expected no alert on first telemetry, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

func TestGeofenceRule_StableInsideNoAlert(t *testing.T) {
	callCount := 0
	repo := &mockGeofenceRepo{
		checkFn: func(_ context.Context, tenantID string, lat, lng float64) ([]alert.Geofence, error) {
			callCount++
			return []alert.Geofence{
				{ID: "fence-1", Name: "Warehouse A"},
			}, nil
		},
	}
	rule := alert.NewGeofenceRule(repo)
	ctx := context.Background()

	// First call: initialise state, no alert.
	a, ok := rule.Evaluate(ctx, tele("d1", 10.0, 20.0, 0))
	if ok {
		t.Fatalf("expected no alert on first call, got %+v", a)
	}

	// Second call: still inside, no alert.
	a, ok = rule.Evaluate(ctx, tele("d1", 10.0, 20.0, 0))
	if ok {
		t.Errorf("expected no alert when still inside, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

func TestGeofenceRule_ExitAlert(t *testing.T) {
	callCount := 0
	repo := &mockGeofenceRepo{
		checkFn: func(_ context.Context, tenantID string, lat, lng float64) ([]alert.Geofence, error) {
			callCount++
			if callCount == 1 {
				return []alert.Geofence{
					{ID: "fence-1", Name: "Warehouse A"},
				}, nil
			}
			return nil, nil
		},
	}
	rule := alert.NewGeofenceRule(repo)
	ctx := context.Background()

	// First call: inside, initialise state.
	a, ok := rule.Evaluate(ctx, tele("d1", 10.0, 20.0, 0))
	if ok {
		t.Fatalf("expected no alert on first call, got %+v", a)
	}

	// Second call: outside, exit alert expected.
	a, ok = rule.Evaluate(ctx, tele("d1", 30.0, 40.0, 0))
	if !ok {
		t.Fatal("expected exit alert, got none")
	}
	if a == nil {
		t.Fatal("expected non-nil alert")
	}
	if a.Type != alert.AlertGeofenceExit {
		t.Errorf("expected type %q, got %q", alert.AlertGeofenceExit, a.Type)
	}
	if a.Severity != alert.SeverityInfo {
		t.Errorf("expected severity %q, got %q", alert.SeverityInfo, a.Severity)
	}
	wantDetail := "Device exited geofence: fence-1"
	if a.Detail != wantDetail {
		t.Errorf("expected detail %q, got %q", wantDetail, a.Detail)
	}
}

func TestGeofenceRule_EnterAlert(t *testing.T) {
	callCount := 0
	repo := &mockGeofenceRepo{
		checkFn: func(_ context.Context, tenantID string, lat, lng float64) ([]alert.Geofence, error) {
			callCount++
			if callCount == 1 {
				return nil, nil
			}
			return []alert.Geofence{
				{ID: "fence-1", Name: "Warehouse B"},
			}, nil
		},
	}
	rule := alert.NewGeofenceRule(repo)
	ctx := context.Background()

	// First call: outside, initialise state (empty).
	a, ok := rule.Evaluate(ctx, tele("d1", 10.0, 20.0, 0))
	if ok {
		t.Fatalf("expected no alert on first call, got %+v", a)
	}

	// Second call: inside, enter alert expected.
	a, ok = rule.Evaluate(ctx, tele("d1", 10.0, 20.0, 0))
	if !ok {
		t.Fatal("expected enter alert, got none")
	}
	if a == nil {
		t.Fatal("expected non-nil alert")
	}
	if a.Type != alert.AlertGeofenceEnter {
		t.Errorf("expected type %q, got %q", alert.AlertGeofenceEnter, a.Type)
	}
	if a.Severity != alert.SeverityInfo {
		t.Errorf("expected severity %q, got %q", alert.SeverityInfo, a.Severity)
	}
	wantDetail := "Device entered geofence: Warehouse B"
	if a.Detail != wantDetail {
		t.Errorf("expected detail %q, got %q", wantDetail, a.Detail)
	}
}

func TestGeofenceRule_NilRepo(t *testing.T) {
	rule := alert.NewGeofenceRule(nil)
	tel := tele("d1", 10.0, 20.0, 0)

	a, ok := rule.Evaluate(context.Background(), tel)
	if ok {
		t.Errorf("expected no alert with nil repo, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

func TestGeofenceRule_RepoError(t *testing.T) {
	repo := &mockGeofenceRepo{
		checkFn: func(_ context.Context, tenantID string, lat, lng float64) ([]alert.Geofence, error) {
			return nil, errors.New("db error")
		},
	}
	rule := alert.NewGeofenceRule(repo)
	ctx := context.Background()

	a, ok := rule.Evaluate(ctx, tele("d1", 10.0, 20.0, 0))
	if ok {
		t.Errorf("expected no alert on repo error, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

func TestGeofenceRule_MultipleDevicesIsolated(t *testing.T) {
	repo := &mockGeofenceRepo{
		checkFn: func(_ context.Context, tenantID string, lat, lng float64) ([]alert.Geofence, error) {
			return []alert.Geofence{
				{ID: "fence-1", Name: "Shared"},
			}, nil
		},
	}
	rule := alert.NewGeofenceRule(repo)
	ctx := context.Background()

	// Device A: first telemetry (initialise).
	a, ok := rule.Evaluate(ctx, tele("dev-a", 1, 2, 0))
	if ok {
		t.Fatalf("expected no alert, got %+v", a)
	}

	// Device B: first telemetry (separate state initialised).
	a, ok = rule.Evaluate(ctx, tele("dev-b", 3, 4, 0))
	if ok {
		t.Fatalf("expected no alert, got %+v", a)
	}

	// Device A: second call, still inside -> no alert.
	a, ok = rule.Evaluate(ctx, tele("dev-a", 1, 2, 0))
	if ok {
		t.Errorf("expected no alert for dev-a (stable inside), got %+v", a)
	}
}

// ===========================================================================
// OfflineRule
// ===========================================================================

func TestOfflineRule_EvaluateTelemetry(t *testing.T) {
	rule := alert.NewOfflineRule()
	tel := tele("d1", 0, 0, 0)

	a, ok := rule.Evaluate(context.Background(), tel)
	if ok {
		t.Errorf("expected no alert from Evaluate on telemetry, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

func TestOfflineRule_EvaluateOffline_Online(t *testing.T) {
	rule := alert.NewOfflineRule()

	a, ok := rule.EvaluateOffline(context.Background(), "d1", true)
	if ok {
		t.Errorf("expected no alert when online, got %+v", a)
	}
	if a != nil {
		t.Errorf("expected nil alert, got %+v", a)
	}
}

func TestOfflineRule_EvaluateOffline_Offline(t *testing.T) {
	rule := alert.NewOfflineRule()
	deviceID := "d1"

	a, ok := rule.EvaluateOffline(context.Background(), deviceID, false)
	if !ok {
		t.Fatal("expected alert when offline, got none")
	}
	if a == nil {
		t.Fatal("expected non-nil alert")
	}
	if a.Type != alert.AlertOffline {
		t.Errorf("expected type %q, got %q", alert.AlertOffline, a.Type)
	}
	if a.Severity != alert.SeverityCritical {
		t.Errorf("expected severity %q, got %q", alert.SeverityCritical, a.Severity)
	}
	if a.DeviceID != deviceID {
		t.Errorf("expected DeviceID %q, got %q", deviceID, a.DeviceID)
	}
	wantDetail := "Device d1 went offline"
	if a.Detail != wantDetail {
		t.Errorf("expected detail %q, got %q", wantDetail, a.Detail)
	}
	if a.Timestamp.IsZero() {
		t.Errorf("expected non-zero Timestamp")
	}
}

func TestOfflineRule_EvaluateOffline_EmptyDeviceID(t *testing.T) {
	rule := alert.NewOfflineRule()

	a, ok := rule.EvaluateOffline(context.Background(), "", false)
	if !ok {
		t.Fatal("expected alert for empty device ID when offline")
	}
	if a == nil {
		t.Fatal("expected non-nil alert")
	}
	if a.DeviceID != "" {
		t.Errorf("expected empty DeviceID, got %q", a.DeviceID)
	}
}
