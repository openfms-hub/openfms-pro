package engine

import (
	"context"
	"fmt"
	"time"

	simulatorconfig "github.com/openfms-hub/open-fms/internal/simulator/config"
)

type Executor interface {
	Execute(context.Context, simulatorconfig.Gateway, simulatorconfig.Scenario, simulatorconfig.Device, int) error
}

type Engine struct {
	config   *simulatorconfig.Config
	executor Executor
	sleep    func(context.Context, time.Duration) error
}

func New(cfg *simulatorconfig.Config, executor Executor) *Engine {
	return &Engine{config: cfg, executor: executor, sleep: sleepContext}
}

func (e *Engine) Run(ctx context.Context) error {
	if e.config == nil || e.executor == nil {
		return fmt.Errorf("simulator engine requires config and executor")
	}
	cycle := 0
	for {
		cycle++
		for _, scenario := range e.config.Scenarios {
			if !scenario.IsEnabled() {
				continue
			}
			for _, device := range scenario.Devices {
				if err := e.executor.Execute(ctx, e.config.Gateway, scenario, device, cycle); err != nil {
					return fmt.Errorf("scenario %q device %q cycle %d: %w", scenario.Name, device.Name, cycle, err)
				}
			}
		}

		if e.config.Runtime.Mode == simulatorconfig.ModeCIOnce ||
			(e.config.Runtime.MaxCycles > 0 && cycle >= e.config.Runtime.MaxCycles) {
			return nil
		}
		delay := scaledDuration(e.config.Runtime.CycleDelay.Duration, e.config.Runtime.TimeScale)
		if err := e.sleep(ctx, delay); err != nil {
			return err
		}
	}
}

func scaledDuration(duration time.Duration, scale float64) time.Duration {
	if scale <= 0 {
		return duration
	}
	return time.Duration(float64(duration) / scale)
}

func sleepContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
