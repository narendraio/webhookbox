// Command ingest runs the webhook receiving service.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/webhookbox/webhookbox/backend/internal/config"
	"github.com/webhookbox/webhookbox/backend/internal/database"
	"github.com/webhookbox/webhookbox/backend/internal/httpx"
	"github.com/webhookbox/webhookbox/backend/internal/logging"
	"github.com/webhookbox/webhookbox/backend/internal/redisx"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ingest:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New("ingest", cfg.LogLevel, cfg.LogFormat)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, 30)
	if err != nil {
		return err
	}
	defer pool.Close()

	rdb, err := redisx.New(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer rdb.Close()

	// Routes are logged by our own structured logger; Gin's debug output is noise.
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return err
	}
	r.Use(httpx.RequestID(), httpx.Logger(log), httpx.Recovery(log))
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) {
		pingCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"postgres": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"postgres": "ok"})
	})
	// Webhook capture routes are added in Phase 2.

	return httpx.Serve(ctx, httpx.NewServer(cfg.IngestAddr, r), 30*time.Second)
}
