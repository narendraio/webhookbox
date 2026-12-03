// Command worker runs replay delivery and retention jobs.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/narendraio/webhookbox/backend/internal/alerts"
	"github.com/narendraio/webhookbox/backend/internal/config"
	"github.com/narendraio/webhookbox/backend/internal/database"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/logging"
	"github.com/narendraio/webhookbox/backend/internal/netguard"
	"github.com/narendraio/webhookbox/backend/internal/redisx"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "worker:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New("worker", cfg.LogLevel, cfg.LogFormat)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, int32(cfg.WorkerConcurrency+2))
	if err != nil {
		return err
	}
	defer pool.Close()

	rdb, err := redisx.New(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer rdb.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	runner := &alerts.Runner{
		Store: store.New(pool),
		Notifier: &alerts.Sender{
			HTTP: netguard.NewClient(15*time.Second, cfg.ReplayAllowPrivateNetworks),
			SMTP: alerts.SMTPConfig{Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername,
				Password: cfg.SMTPPassword, From: cfg.SMTPFrom},
		},
		Log:             log,
		DashboardOrigin: cfg.DashboardOrigin,
		Interval:        cfg.AlertInterval,
	}
	go runner.Run(ctx)
	// Replay processing and retention jobs are added in later phases.

	return httpx.Serve(ctx, httpx.NewServer(cfg.WorkerAddr, mux), 30*time.Second)
}
