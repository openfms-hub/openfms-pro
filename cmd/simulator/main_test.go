package main

import (
	"context"
	"errors"
	"testing"
	"time"

	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
	"github.com/openfms-hub/open-fms/internal/simulator/jtt808client"
)

type fakeReportIntervalSession struct {
	interval time.Duration
}

type fakeCLIJTT808Session struct {
	interval      time.Duration
	sendErrors    []error
	sentLocations int
}

func (s *fakeCLIJTT808Session) Close() error                             { return nil }
func (s *fakeCLIJTT808Session) ReportInterval() time.Duration            { return s.interval }
func (s *fakeCLIJTT808Session) SetReportInterval(interval time.Duration) { s.interval = interval }
func (s *fakeCLIJTT808Session) SendHeartbeat(context.Context) error      { return nil }
func (s *fakeCLIJTT808Session) SendLocation(context.Context, simulatorconfig.Point) error {
	s.sentLocations++
	if len(s.sendErrors) == 0 {
		return nil
	}
	err := s.sendErrors[0]
	s.sendErrors = s.sendErrors[1:]
	return err
}

func TestExecuteJTT808ReconnectsAndResendsFailedPoint(t *testing.T) {
	initial := &fakeCLIJTT808Session{interval: 12 * time.Second, sendErrors: []error{errors.New("gateway restarted")}}
	recovered := &fakeCLIJTT808Session{interval: time.Second}
	dials := 0
	executor := &deviceExecutor{
		timeScale: 1, reconnectBackoffs: []time.Duration{0, 0},
		dialJTT808: func(context.Context, jtt808client.Options) (cliJTT808Session, error) {
			dials++
			switch dials {
			case 1:
				return initial, nil
			case 2:
				return nil, errors.New("gateway unavailable")
			default:
				return recovered, nil
			}
		},
	}
	gateway := simulatorconfig.Gateway{Host: "gateway", Ports: map[string]int{"jtt808": 7611}}
	device := simulatorconfig.Device{
		Protocol: "jtt808", Identity: simulatorconfig.Identity{TerminalID: "13800001002"},
		Interval: simulatorconfig.Duration{Duration: 5 * time.Second},
		Route:    []simulatorconfig.Point{{Latitude: 31.2, Longitude: 121.4}},
	}
	if err := executor.executeJTT808(context.Background(), gateway, simulatorconfig.Scenario{Name: "restart"}, device, 1); err != nil {
		t.Fatal(err)
	}
	if dials != 3 || initial.sentLocations != 1 || recovered.sentLocations != 1 {
		t.Fatalf("dials=%d initial sends=%d recovered sends=%d", dials, initial.sentLocations, recovered.sentLocations)
	}
	if recovered.interval != 12*time.Second {
		t.Fatalf("recovered interval=%v, want 12s", recovered.interval)
	}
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
