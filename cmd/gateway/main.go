package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt808"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/jtt1078"
	"github.com/openfms-hub/open-fms/internal/gateway/codec/teltonikafmb"
	"github.com/openfms-hub/open-fms/internal/gateway/server"
	"github.com/openfms-hub/open-fms/internal/gateway/session"
	"github.com/openfms-hub/open-fms/internal/infra/config"
	"github.com/openfms-hub/open-fms/internal/infra/logging"
	"github.com/openfms-hub/open-fms/internal/infra/redis"
	"github.com/openfms-hub/open-fms/internal/core/protocol"
)

func main() {
	cfg := config.Load()
	logging.Setup(cfg.LogLevel)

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

	servers := make([]*server.Server, 0, 2)
	for _, codec := range protocol.All() {
		s := &server.Server{
			Codec:    codec,
			Manager:  mgr,
			Redis:    rdb,
			TenantID: tenantID,
		}
		servers = append(servers, s)
		go func(srv *server.Server) {
			if err := srv.Listen(); err != nil {
				slog.Error("gateway server stopped", "codec", srv.Codec.Name(), "err", err)
			}
		}(s)
	}

	slog.Info("gateway started", "codecs", len(servers), "tenant", tenantID, "online_devices", mgr.OnlineCount())

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh
	slog.Info("shutdown signal received", "signal", sig.String())

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, srv := range servers {
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("server shutdown error", "codec", srv.Codec.Name(), "err", err)
		}
	}

	if err := rdb.Close(); err != nil {
		slog.Error("redis close error", "err", err)
	}

	slog.Info("gateway shutdown complete")
}
