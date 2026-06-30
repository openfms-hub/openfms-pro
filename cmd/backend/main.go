package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/openfms-hub/open-fms/internal/api/router"
	"github.com/openfms-hub/open-fms/internal/infra/config"
	"github.com/openfms-hub/open-fms/internal/infra/db"
	"github.com/openfms-hub/open-fms/internal/infra/logging"
	"github.com/openfms-hub/open-fms/internal/infra/redis"
	"github.com/openfms-hub/open-fms/internal/service/alert"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	"github.com/openfms-hub/open-fms/internal/service/ws"
)

func main() {
	cfg := config.Load()
	logging.Setup(cfg.LogLevel)

	database, err := db.New(cfg.PostgresDSN())
	if err != nil {
		slog.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer database.Close()

	if err := db.RunMigrations(cfg.PostgresDSN(), "migrations"); err != nil {
		slog.Warn("migrations failed (may already be applied)", "err", err)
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

	hub := ws.NewHub(rdb)
	go hub.Run(context.Background())

	wsHandler := ws.NewWSHandler(hub, jwtSvc)

	alertRepo := newAlertRepoAdapter(repos.Alerts)
	alertEngine := alert.NewEngine(alertRepo, rdb, slog.Default())
	alertEngine.AddRule(alert.NewOverspeedRule(120))
	go func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if err := alertEngine.Run(ctx); err != nil {
			slog.Error("alert engine stopped", "err", err)
		}
	}()

	handler := router.New(&router.Deps{
		Repos:     repos,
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
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	slog.Info("backend shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
	slog.Info("backend shutdown complete")
}
