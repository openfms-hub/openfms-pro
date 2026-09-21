package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/openfms-hub/open-fms/internal/simulator/consoleapi"
	"github.com/openfms-hub/open-fms/internal/simulator/credentialfile"
	simruntime "github.com/openfms-hub/open-fms/internal/simulator/runtime"
)

//go:embed web/*
var webAssets embed.FS

var (
	buildVersion = "dev"
	buildCommit  = "dev"
	buildTime    = "dev"
)

func main() {
	assets, err := fs.Sub(webAssets, "web")
	if err != nil {
		log.Fatalf("load console assets: %v", err)
	}
	credentialDir := os.Getenv("SIMULATOR_CREDENTIAL_DIR")
	if credentialDir == "" {
		credentialDir = "/var/lib/openfms-simulator/credentials"
	}
	credentialStore, err := credentialfile.New(credentialDir)
	if err != nil {
		log.Fatalf("initialize simulator credentials: %v", err)
	}
	manager := simruntime.NewManager(simruntime.WithCredentialCache(credentialStore))
	defer manager.Shutdown()
	addr := os.Getenv("SIMULATOR_CONSOLE_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	buildInfo := consoleapi.BuildInfo{Version: buildVersion, Commit: buildCommit, Time: buildTime}
	server := &http.Server{Addr: addr, Handler: consoleapi.NewWithBuildInfo(manager, assets, buildInfo), ReadHeaderTimeout: 10 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		manager.Shutdown()
		_ = server.Shutdown(shutdownCtx)
	}()
	log.Printf("event=simulator_console_started addr=%s", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve simulator console: %v", err)
	}
}
