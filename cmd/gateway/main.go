package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/openfms-hub/open-fms/internal/core/protocol"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt1078"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/teltonikafmb"
	commanddispatcher "github.com/openfms-hub/open-fms/internal/gateway/command"
	"github.com/openfms-hub/open-fms/internal/gateway/server"
	"github.com/openfms-hub/open-fms/internal/gateway/session"
	"github.com/openfms-hub/open-fms/internal/infra/config"
	"github.com/openfms-hub/open-fms/internal/infra/logging"
	"github.com/openfms-hub/open-fms/internal/infra/redis"
)

func main() {
	cfg := config.Load()
	logging.Setup(cfg.LogLevel)
	if err := cfg.ValidateGateway(); err != nil {
		slog.Error("invalid gateway configuration", "err", err)
		os.Exit(1)
	}

	_ = jtt808.Codec{}
	_ = jtt1078.Codec{}
	_ = teltonikafmb.Codec{}

	rdb, err := redis.New(cfg.RedisAddr())
	if err != nil {
		slog.Error("failed to connect to redis", "addr", cfg.RedisAddr(), "err", err)
		os.Exit(1)
	}
	slog.Info("redis connected", "addr", cfg.RedisAddr())

	mgr := session.NewManager().WithRedis(rdb)

	tenantID := cfg.TenantID
	if tenantID == "" {
		tenantID = "default"
	}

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

	codecs := protocol.All()
	for i, codec := range codecs {
		if codec.Name() == "jtt808" {
			codecs[i] = &jtt808.Codec{CredentialStore: rdb, TenantID: tenantID, RegistrationMode: cfg.GatewayJTT808RegistrationMode, CredentialTTL: cfg.GatewayJTT808CredentialTTL, CredentialCapacity: cfg.GatewayJTT808CredentialCapacity}
		}
	}
	servers := make([]*server.Server, 0, len(codecs))
	for _, codec := range codecs {
		s := &server.Server{
			Codec:            codec,
			Manager:          mgr,
			Redis:            rdb,
			Diagnostics:      rdb,
			TenantID:         tenantID,
			Port:             gatewayPort(cfg, codec.Name()),
			HandshakeTimeout: cfg.GatewayHandshakeTimeout,
		}
		servers = append(servers, s)
		workers.Add(1)
		go func(srv *server.Server) {
			defer workers.Done()
			if err := srv.Listen(); err != nil {
				slog.Error("gateway server stopped", "codec", srv.Codec.Name(), "err", err)
				reportFatal(err)
				stop()
			}
		}(s)
	}

	dispatcher := commanddispatcher.NewDispatcher(servers, rdb, slog.Default())
	workers.Add(1)
	go func() {
		defer workers.Done()
		if err := dispatcher.Run(rootCtx); err != nil && err != context.Canceled {
			slog.Error("gateway command dispatcher stopped", "err", err)
			reportFatal(err)
			stop()
		}
	}()

	slog.Info("gateway started", "codecs", len(servers), "tenant", tenantID, "online_devices", mgr.OnlineCount())

	fatalErr := waitForShutdown(rootCtx, fatalErrCh)
	if fatalErr != nil {
		slog.Error("gateway shutting down after fatal server error", "err", fatalErr)
	}
	if fatalErr == nil {
		slog.Info("gateway shutting down")
	}
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, srv := range servers {
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown error", "codec", srv.Codec.Name(), "err", err)
		}
	}
	waitCh := make(chan struct{})
	go func() {
		workers.Wait()
		close(waitCh)
	}()
	select {
	case <-waitCh:
	case <-shutdownCtx.Done():
		slog.Warn("gateway worker shutdown timeout", "err", shutdownCtx.Err())
	}

	if err := rdb.Close(); err != nil {
		slog.Error("redis close error", "err", err)
	}

	slog.Info("gateway shutdown complete")
	if fatalErr != nil {
		os.Exit(1)
	}
}

func gatewayPort(cfg *config.Config, codecName string) int {
	switch codecName {
	case "jtt808":
		return cfg.GatewayJTT808Port
	case "jtt1078":
		return cfg.GatewayJTT1078Port
	case "teltonika-fmb":
		return cfg.GatewayTeltonikaPort
	default:
		return 0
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
