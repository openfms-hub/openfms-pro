package repository

import "time"

const runtimeFreshnessThreshold = 15 * time.Minute

type RuntimeFreshness string

const (
	RuntimeFreshnessFresh   RuntimeFreshness = "fresh"
	RuntimeFreshnessStale   RuntimeFreshness = "stale"
	RuntimeFreshnessMissing RuntimeFreshness = "missing"
)

type RuntimeSummaryInput struct {
	Now               time.Time
	LatestTelemetryAt *time.Time
	LastReceivedAt    *time.Time
	PositionRequired  bool
	PositionPresent   bool
	SourceDeviceID    string
	SourceDeviceName  string
}

type RuntimeSummary struct {
	Status           RuntimeFreshness
	Reason           string
	DataAgeSeconds   int64
	DataDelaySeconds int64
	SourceDeviceID   string
	SourceDeviceName string
}

func BuildRuntimeSummary(input RuntimeSummaryInput) RuntimeSummary {
	now := input.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	summary := RuntimeSummary{
		SourceDeviceID:   input.SourceDeviceID,
		SourceDeviceName: input.SourceDeviceName,
	}

	if input.LatestTelemetryAt == nil {
		summary.Status = RuntimeFreshnessMissing
		summary.Reason = "telemetry_missing"
		return summary
	}

	summary.DataAgeSeconds = nonNegativeSeconds(now.Sub(*input.LatestTelemetryAt))
	if input.LastReceivedAt != nil {
		summary.DataDelaySeconds = nonNegativeSeconds(input.LastReceivedAt.Sub(*input.LatestTelemetryAt))
	}

	if input.PositionRequired && !input.PositionPresent {
		summary.Status = RuntimeFreshnessStale
		summary.Reason = "position_missing"
		return summary
	}

	if now.Sub(*input.LatestTelemetryAt) > runtimeFreshnessThreshold {
		summary.Status = RuntimeFreshnessStale
		summary.Reason = "telemetry_stale"
		return summary
	}

	summary.Status = RuntimeFreshnessFresh
	summary.Reason = "telemetry_recent"
	return summary
}

func nonNegativeSeconds(duration time.Duration) int64 {
	if duration < 0 {
		return 0
	}

	return int64(duration.Seconds())
}
