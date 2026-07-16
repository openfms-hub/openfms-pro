package engine

import (
	"context"
	"reflect"
	"testing"
	"time"

	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
)

type recordingExecutor struct{ calls []string }

func (r *recordingExecutor) Execute(_ context.Context, _ simulatorconfig.Gateway, scenario simulatorconfig.Scenario, device simulatorconfig.Device, cycle int) error {
	r.calls = append(r.calls, scenario.Name+":"+device.Name+":"+string(rune('0'+cycle)))
	return nil
}

func TestCIOnceExecutesDeterministicallyOnce(t *testing.T) {
	cfg := testConfig(simulatorconfig.ModeCIOnce, 0)
	recorder := &recordingExecutor{}
	engine := New(cfg, recorder)
	if err := engine.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []string{"alpha:first:1", "alpha:second:1"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %#v, want %#v", recorder.calls, want)
	}
}

func TestDemoLoopHonorsMaxCycles(t *testing.T) {
	cfg := testConfig(simulatorconfig.ModeDemoLoop, 2)
	recorder := &recordingExecutor{}
	engine := New(cfg, recorder)
	engine.sleep = func(context.Context, time.Duration) error { return nil }
	if err := engine.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []string{"alpha:first:1", "alpha:second:1", "alpha:first:2", "alpha:second:2"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %#v, want %#v", recorder.calls, want)
	}
}

func TestScaledDuration(t *testing.T) {
	if got := scaledDuration(10*time.Second, 2); got != 5*time.Second {
		t.Fatalf("scaled duration = %v", got)
	}
}

func testConfig(mode string, maxCycles int) *simulatorconfig.Config {
	return &simulatorconfig.Config{
		Runtime:   simulatorconfig.Runtime{Mode: mode, MaxCycles: maxCycles, TimeScale: 1},
		Scenarios: []simulatorconfig.Scenario{{Name: "alpha", Devices: []simulatorconfig.Device{{Name: "first"}, {Name: "second"}}}},
	}
}
