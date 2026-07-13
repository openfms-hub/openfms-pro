package repository

import (
	"testing"
	"time"
)

func TestBuildRuntimeSummaryFresh(t *testing.T) {
	now := time.Date(2026, 7, 13, 10, 30, 0, 0, time.UTC)
	latestTelemetryAt := now.Add(-5 * time.Minute)
	lastReceivedAt := latestTelemetryAt.Add(12 * time.Second)

	summary := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:               now,
		LatestTelemetryAt: &latestTelemetryAt,
		LastReceivedAt:    &lastReceivedAt,
		SourceDeviceID:    "device-123",
		SourceDeviceName:  "Vehicle Tracker",
	})

	if summary.Status != RuntimeFreshnessFresh {
		t.Fatalf("Status = %q, want %q", summary.Status, RuntimeFreshnessFresh)
	}
	if summary.Reason != "telemetry_recent" {
		t.Fatalf("Reason = %q, want telemetry_recent", summary.Reason)
	}
	if summary.DataAgeSeconds != 300 {
		t.Fatalf("DataAgeSeconds = %d, want 300", summary.DataAgeSeconds)
	}
	if summary.DataDelaySeconds != 12 {
		t.Fatalf("DataDelaySeconds = %d, want 12", summary.DataDelaySeconds)
	}
	if summary.SourceDeviceID != "device-123" {
		t.Fatalf("SourceDeviceID = %q, want device-123", summary.SourceDeviceID)
	}
	if summary.SourceDeviceName != "Vehicle Tracker" {
		t.Fatalf("SourceDeviceName = %q, want Vehicle Tracker", summary.SourceDeviceName)
	}
}

func TestBuildRuntimeSummaryStale(t *testing.T) {
	now := time.Date(2026, 7, 13, 10, 30, 0, 0, time.UTC)
	latestTelemetryAt := now.Add(-16 * time.Minute)

	summary := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:               now,
		LatestTelemetryAt: &latestTelemetryAt,
	})

	if summary.Status != RuntimeFreshnessStale {
		t.Fatalf("Status = %q, want %q", summary.Status, RuntimeFreshnessStale)
	}
	if summary.Reason != "telemetry_stale" {
		t.Fatalf("Reason = %q, want telemetry_stale", summary.Reason)
	}
	if summary.DataAgeSeconds != 960 {
		t.Fatalf("DataAgeSeconds = %d, want 960", summary.DataAgeSeconds)
	}
}

func TestBuildRuntimeSummaryMissingTelemetry(t *testing.T) {
	now := time.Date(2026, 7, 13, 10, 30, 0, 0, time.UTC)

	summary := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:              now,
		SourceDeviceID:   "device-456",
		SourceDeviceName: "Backup Tracker",
	})

	if summary.Status != RuntimeFreshnessMissing {
		t.Fatalf("Status = %q, want %q", summary.Status, RuntimeFreshnessMissing)
	}
	if summary.Reason != "telemetry_missing" {
		t.Fatalf("Reason = %q, want telemetry_missing", summary.Reason)
	}
	if summary.DataAgeSeconds != 0 {
		t.Fatalf("DataAgeSeconds = %d, want 0", summary.DataAgeSeconds)
	}
	if summary.DataDelaySeconds != 0 {
		t.Fatalf("DataDelaySeconds = %d, want 0", summary.DataDelaySeconds)
	}
	if summary.SourceDeviceID != "device-456" {
		t.Fatalf("SourceDeviceID = %q, want device-456", summary.SourceDeviceID)
	}
	if summary.SourceDeviceName != "Backup Tracker" {
		t.Fatalf("SourceDeviceName = %q, want Backup Tracker", summary.SourceDeviceName)
	}
}

func TestBuildRuntimeSummaryPositionMissing(t *testing.T) {
	now := time.Date(2026, 7, 13, 10, 30, 0, 0, time.UTC)
	latestTelemetryAt := now.Add(-3 * time.Minute)

	summary := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:               now,
		LatestTelemetryAt: &latestTelemetryAt,
		PositionRequired:  true,
		PositionPresent:   false,
	})

	if summary.Status != RuntimeFreshnessStale {
		t.Fatalf("Status = %q, want %q", summary.Status, RuntimeFreshnessStale)
	}
	if summary.Reason != "position_missing" {
		t.Fatalf("Reason = %q, want position_missing", summary.Reason)
	}
	if summary.DataAgeSeconds != 180 {
		t.Fatalf("DataAgeSeconds = %d, want 180", summary.DataAgeSeconds)
	}
}
