// Command api runs the WebhookBox REST API.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/webhookbox/webhookbox/backend/internal/api"
	"github.com/webhookbox/webhookbox/backend/internal/config"
	"github.com/webhookbox/webhookbox/backend/internal/database"
	"github.com/webhookbox/webhookbox/backend/internal/httpx"
	"github.com/webhookbox/webhookbox/backend/internal/logging"
	"github.com/webhookbox/webhookbox/backend/internal/redisx"
	"github.com/webhookbox/webhookbox/backend/internal/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.ValidateAPI(); err != nil {
		return err
	}
	log := logging.New("api", cfg.LogLevel, cfg.LogFormat)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, 20)
	if err != nil {
		return err
	}
	defer pool.Close()
	if cfg.MigrateOnStart {
		if err := database.Migrate(ctx, pool); err != nil {
			return err
		}
	}

	rdb, err := redisx.New(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer rdb.Close()

	srv := api.New(cfg, log, store.New(pool), rdb)
	handler, err := srv.Handler()
	if err != nil {
		return err
	}
	go srv.RunRealtime(ctx)
	return httpx.Serve(ctx, httpx.NewServer(cfg.APIAddr, handler), 15*time.Second)
}
