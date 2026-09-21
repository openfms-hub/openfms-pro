package main

import (
	"testing"
	"time"
)

type fakeReportIntervalSession struct {
	interval time.Duration
}

func (s *fakeReportIntervalSession) ReportInterval() time.Duration { return s.interval }

func TestCurrentReportIntervalUsesCommandUpdatedSessionValue(t *testing.T) {
	session := &fakeReportIntervalSession{interval: 12 * time.Second}
	if got := currentReportInterval(session, 5*time.Second); got != 12*time.Second {
		t.Fatalf("currentReportInterval = %v, want command-updated 12s", got)
	}
}

func TestCurrentReportIntervalPreservesPreviousValueAcrossReconnectFallback(t *testing.T) {
	if got := currentReportInterval(&fakeReportIntervalSession{}, 12*time.Second); got != 12*time.Second {
		t.Fatalf("currentReportInterval = %v, want previous 12s", got)
	}
}
