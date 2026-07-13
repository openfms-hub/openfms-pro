package repository

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBuildRuntimeSummaryFresh(t *testing.T) {
	now := time.Date(2026, 7, 13, 10, 30, 0, 0, time.UTC)
	latestTelemetryAt := now.Add(-5 * time.Minute)
	lastReceivedAt := latestTelemetryAt.Add(12 * time.Second)
	sourceDeviceID := uuid.New()

	var freshnessStatus RuntimeFreshnessStatus = RuntimeFreshnessFresh
	if freshnessStatus != "fresh" {
		t.Fatalf("RuntimeFreshnessFresh = %q, want fresh", freshnessStatus)
	}
	if RuntimeFreshnessThreshold != 15*time.Minute {
		t.Fatalf("RuntimeFreshnessThreshold = %s, want 15m0s", RuntimeFreshnessThreshold)
	}

	summary := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:               now,
		LatestTelemetryAt: &latestTelemetryAt,
		LastReceivedAt:    &lastReceivedAt,
		SourceDeviceID:    &sourceDeviceID,
		SourceDeviceName:  "Vehicle Tracker",
	})

	if summary.FreshnessStatus != RuntimeFreshnessFresh {
		t.Fatalf("FreshnessStatus = %q, want %q", summary.FreshnessStatus, RuntimeFreshnessFresh)
	}
	if summary.FreshnessReason != "telemetry_recent" {
		t.Fatalf("FreshnessReason = %q, want telemetry_recent", summary.FreshnessReason)
	}
	if summary.LatestTelemetryAt != &latestTelemetryAt {
		t.Fatalf("LatestTelemetryAt pointer was not preserved")
	}
	if summary.LastReceivedAt != &lastReceivedAt {
		t.Fatalf("LastReceivedAt pointer was not preserved")
	}
	if summary.DataAgeSeconds == nil || *summary.DataAgeSeconds != 300 {
		t.Fatalf("DataAgeSeconds = %v, want 300", summary.DataAgeSeconds)
	}
	if summary.DataDelaySeconds == nil || *summary.DataDelaySeconds != 12 {
		t.Fatalf("DataDelaySeconds = %v, want 12", summary.DataDelaySeconds)
	}
	if summary.SourceDeviceID != &sourceDeviceID {
		t.Fatalf("SourceDeviceID pointer was not preserved")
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

	if summary.FreshnessStatus != RuntimeFreshnessStale {
		t.Fatalf("FreshnessStatus = %q, want %q", summary.FreshnessStatus, RuntimeFreshnessStale)
	}
	if summary.FreshnessReason != "telemetry_stale" {
		t.Fatalf("FreshnessReason = %q, want telemetry_stale", summary.FreshnessReason)
	}
	if summary.LatestTelemetryAt != &latestTelemetryAt {
		t.Fatalf("LatestTelemetryAt pointer was not preserved")
	}
	if summary.DataAgeSeconds == nil || *summary.DataAgeSeconds != 960 {
		t.Fatalf("DataAgeSeconds = %v, want 960", summary.DataAgeSeconds)
	}
	if summary.DataDelaySeconds != nil {
		t.Fatalf("DataDelaySeconds = %v, want nil", summary.DataDelaySeconds)
	}
}

func TestBuildRuntimeSummaryMissingTelemetry(t *testing.T) {
	now := time.Date(2026, 7, 13, 10, 30, 0, 0, time.UTC)
	lastReceivedAt := now.Add(-1 * time.Minute)
	sourceDeviceID := uuid.New()

	summary := BuildRuntimeSummary(RuntimeSummaryInput{
		Now:            now,
		LastReceivedAt: &lastReceivedAt,
		SourceDeviceID: &sourceDeviceID,

		SourceDeviceName: "Backup Tracker",
	})

	if summary.FreshnessStatus != RuntimeFreshnessMissing {
		t.Fatalf("FreshnessStatus = %q, want %q", summary.FreshnessStatus, RuntimeFreshnessMissing)
	}
	if summary.FreshnessReason != "telemetry_missing" {
		t.Fatalf("FreshnessReason = %q, want telemetry_missing", summary.FreshnessReason)
	}
	if summary.LatestTelemetryAt != nil {
		t.Fatalf("LatestTelemetryAt = %v, want nil", summary.LatestTelemetryAt)
	}
	if summary.LastReceivedAt != &lastReceivedAt {
		t.Fatalf("LastReceivedAt pointer was not preserved")
	}
	if summary.DataAgeSeconds != nil {
		t.Fatalf("DataAgeSeconds = %v, want nil", summary.DataAgeSeconds)
	}
	if summary.DataDelaySeconds != nil {
		t.Fatalf("DataDelaySeconds = %v, want nil", summary.DataDelaySeconds)
	}
	if summary.SourceDeviceID != &sourceDeviceID {
		t.Fatalf("SourceDeviceID pointer was not preserved")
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
		RequiresPosition:  true,
		HasPosition:       false,
	})

	if summary.FreshnessStatus != RuntimeFreshnessStale {
		t.Fatalf("FreshnessStatus = %q, want %q", summary.FreshnessStatus, RuntimeFreshnessStale)
	}
	if summary.FreshnessReason != "position_missing" {
		t.Fatalf("FreshnessReason = %q, want position_missing", summary.FreshnessReason)
	}
	if summary.DataAgeSeconds == nil || *summary.DataAgeSeconds != 180 {
		t.Fatalf("DataAgeSeconds = %v, want 180", summary.DataAgeSeconds)
	}
}
