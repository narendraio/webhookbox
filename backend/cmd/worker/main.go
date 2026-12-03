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

	"github.com/narendraio/webhookbox/backend/internal/config"
	"github.com/narendraio/webhookbox/backend/internal/database"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/logging"
	"github.com/narendraio/webhookbox/backend/internal/redisx"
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
	_ = logging.New("worker", cfg.LogLevel, cfg.LogFormat)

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
	// Replay processing and retention jobs are added in Phases 4 and 6.

	return httpx.Serve(ctx, httpx.NewServer(cfg.WorkerAddr, mux), 30*time.Second)
}
