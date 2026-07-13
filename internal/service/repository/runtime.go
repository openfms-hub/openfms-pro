package repository

import (
	"time"

	"github.com/google/uuid"
)

const RuntimeFreshnessThreshold = 15 * time.Minute

type RuntimeFreshnessStatus string

const (
	RuntimeFreshnessFresh   RuntimeFreshnessStatus = "fresh"
	RuntimeFreshnessStale   RuntimeFreshnessStatus = "stale"
	RuntimeFreshnessMissing RuntimeFreshnessStatus = "missing"
)

type RuntimeSummaryInput struct {
	Now               time.Time
	LatestTelemetryAt *time.Time
	LastReceivedAt    *time.Time
	RequiresPosition  bool
	HasPosition       bool
	SourceDeviceID    *uuid.UUID
	SourceDeviceName  string
}

type RuntimeSummary struct {
	FreshnessStatus   RuntimeFreshnessStatus
	FreshnessReason   string
	LatestTelemetryAt *time.Time
	LastReceivedAt    *time.Time
	DataAgeSeconds    *int64
	DataDelaySeconds  *int64
	SourceDeviceID    *uuid.UUID
	SourceDeviceName  string
}

func BuildRuntimeSummary(input RuntimeSummaryInput) RuntimeSummary {
	now := input.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	summary := RuntimeSummary{
		LatestTelemetryAt: input.LatestTelemetryAt,
		LastReceivedAt:    input.LastReceivedAt,
		SourceDeviceID:    input.SourceDeviceID,
		SourceDeviceName:  input.SourceDeviceName,
	}

	if input.LatestTelemetryAt == nil {
		summary.FreshnessStatus = RuntimeFreshnessMissing
		summary.FreshnessReason = "telemetry_missing"
		return summary
	}

	dataAgeSeconds := nonNegativeSeconds(now.Sub(*input.LatestTelemetryAt))
	summary.DataAgeSeconds = &dataAgeSeconds
	if input.LastReceivedAt != nil {
		dataDelaySeconds := nonNegativeSeconds(input.LastReceivedAt.Sub(*input.LatestTelemetryAt))
		summary.DataDelaySeconds = &dataDelaySeconds
	}

	if input.RequiresPosition && !input.HasPosition {
		summary.FreshnessStatus = RuntimeFreshnessStale
		summary.FreshnessReason = "position_missing"
		return summary
	}

	if now.Sub(*input.LatestTelemetryAt) > RuntimeFreshnessThreshold {
		summary.FreshnessStatus = RuntimeFreshnessStale
		summary.FreshnessReason = "telemetry_stale"
		return summary
	}

	summary.FreshnessStatus = RuntimeFreshnessFresh
	summary.FreshnessReason = "telemetry_recent"
	return summary
}

func nonNegativeSeconds(duration time.Duration) int64 {
	if duration < 0 {
		return 0
	}

	return int64(duration.Seconds())
}
