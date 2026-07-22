package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/openfms-hub/open-fms/internal/api/router"
	"github.com/openfms-hub/open-fms/internal/infra/config"
	"github.com/openfms-hub/open-fms/internal/infra/db"
	"github.com/openfms-hub/open-fms/internal/infra/logging"
	"github.com/openfms-hub/open-fms/internal/infra/redis"
	"github.com/openfms-hub/open-fms/internal/service/alert"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	commandservice "github.com/openfms-hub/open-fms/internal/service/command"
	"github.com/openfms-hub/open-fms/internal/service/device"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	"github.com/openfms-hub/open-fms/internal/service/telemetry"
	"github.com/openfms-hub/open-fms/internal/service/ws"
)

func main() {
	cfg := config.Load()
	logging.Setup(cfg.LogLevel)
	if err := cfg.ValidateBackend(); err != nil {
		slog.Error("invalid backend configuration", "err", err)
		os.Exit(1)
	}

	database, err := db.New(cfg.PostgresDSN())
	if err != nil {
		slog.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer database.Close()

	if err := db.RunMigrations(cfg.PostgresDSN(), "migrations"); err != nil {
		slog.Error("migrations failed", "err", err)
		os.Exit(1)
	}

	rdb, err := redis.New(cfg.RedisAddr())
	if err != nil {
		slog.Error("failed to connect to redis", "addr", cfg.RedisAddr(), "err", err)
		os.Exit(1)
	}
	defer rdb.Close()

	repos := repository.NewRepositories(database.DB)

	jwtSvc := auth.NewJWTService(cfg.JWTSecret)
	msgs := auth.NewMessageStore()

	permChecker := newDBPermChecker(repos)
	authSvc := auth.NewAuthService(jwtSvc, newAuthUserRepo(repos), permChecker)

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	var workers sync.WaitGroup
	fatalErrCh := make(chan error, 1)
	reportFatal := func(err error) {
		select {
		case fatalErrCh <- err:
		default:
		}
	}

	hub := ws.NewHub(rdb)
	workers.Add(1)
	go func() {
		defer workers.Done()
		if err := hub.Run(rootCtx); err != nil && err != context.Canceled {
			slog.Error("websocket hub stopped", "err", err)
			reportFatal(err)
		}
	}()

	telemetryIngest := telemetry.NewIngestServiceWithDiagnostics(repos.Telemetry, repos.Devices, repos.Ingestion, rdb, slog.Default())
	workers.Add(1)
	go func() {
		defer workers.Done()
		if err := telemetryIngest.Run(rootCtx); err != nil && err != context.Canceled {
			slog.Error("telemetry ingest stopped", "err", err)
			reportFatal(err)
		}
	}()

	diagnosticIngest := telemetry.NewDiagnosticIngestService(repos.Ingestion, rdb, slog.Default())
	workers.Add(1)
	go func() {
		defer workers.Done()
		if err := diagnosticIngest.Run(rootCtx); err != nil && err != context.Canceled {
			slog.Error("ingestion diagnostic service stopped", "err", err)
			reportFatal(err)
		}
	}()

	deviceStatus := device.NewStatusService(repos.Devices, rdb, slog.Default())
	workers.Add(1)
	go func() {
		defer workers.Done()
		if err := deviceStatus.Run(rootCtx); err != nil && err != context.Canceled {
			slog.Error("device status service stopped", "err", err)
			reportFatal(err)
		}
	}()

	commandResponses := commandservice.NewResponseWorker(repos, rdb, slog.Default())
	workers.Add(1)
	go func() {
		defer workers.Done()
		if err := commandResponses.Run(rootCtx); err != nil && err != context.Canceled {
			slog.Error("command response worker stopped", "err", err)
			reportFatal(err)
		}
	}()

	wsHandler := ws.NewWSHandler(hub, jwtSvc, authSvc)

	alertEngine := alert.NewEngineWithContext(repos.Alerts, repos.Events, repos.Tenants, repos.Devices, rdb, slog.Default())
	alertEngine.AddRule(alert.NewTerminalAlarmRule())
	alertEngine.AddRule(alert.NewOverspeedRule(120))
	workers.Add(1)
	go func() {
		defer workers.Done()
		if err := alertEngine.Run(rootCtx); err != nil && err != context.Canceled {
			slog.Error("alert engine stopped", "err", err)
			reportFatal(err)
		}
	}()

	handler := router.New(&router.Deps{
		Repos:     repos,
		DB:        database.DB,
		Redis:     rdb,
		AuthSvc:   authSvc,
		JWTSvc:    jwtSvc,
		Msgs:      msgs,
		WSHandler: wsHandler,
	})

	addr := ":" + strconv.Itoa(cfg.APIHTTPPort)
	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}

	go func() {
		slog.Info("backend API listening", "port", cfg.APIHTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "err", err)
			reportFatal(err)
			stop()
		}
	}()

	fatalErr := waitForShutdown(rootCtx, fatalErrCh)
	if fatalErr != nil {
		slog.Error("backend shutting down after fatal worker error", "err", fatalErr)
		stop()
	}
	if fatalErr == nil {
		slog.Info("backend shutting down")
	}
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", "err", err)
	}
	waitCh := make(chan struct{})
	go func() {
		workers.Wait()
		close(waitCh)
	}()
	select {
	case <-waitCh:
	case <-shutdownCtx.Done():
		slog.Warn("worker shutdown timeout", "err", shutdownCtx.Err())
	}
	slog.Info("backend shutdown complete")
	if fatalErr != nil {
		os.Exit(1)
	}
}

func waitForShutdown(ctx context.Context, fatalErrCh <-chan error) error {
	select {
	case <-ctx.Done():
		select {
		case err := <-fatalErrCh:
			return err
		default:
			return nil
		}
	case err := <-fatalErrCh:
		return err
	}
}
