// Package api implements the WebhookBox REST API.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/narendraio/webhookbox/backend/internal/alerts"
	"github.com/narendraio/webhookbox/backend/internal/auth"
	"github.com/narendraio/webhookbox/backend/internal/config"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/netguard"
	"github.com/narendraio/webhookbox/backend/internal/ratelimit"
	"github.com/narendraio/webhookbox/backend/internal/realtime"
	"github.com/narendraio/webhookbox/backend/internal/redisx"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

const sessionCookie = "wb_session"

// Server holds the API dependencies.
type Server struct {
	cfg         *config.Config
	log         *slog.Logger
	store       *store.Store
	redis       *redis.Client
	signer      *auth.Signer
	authLimiter *ratelimit.Keyed
	hub         *realtime.Hub
	alertSender alerts.Notifier
	testLimiter *ratelimit.Keyed
}

// New returns an API server.
func New(cfg *config.Config, log *slog.Logger, st *store.Store, rdb *redis.Client) *Server {
	return &Server{
		cfg:    cfg,
		log:    log,
		store:  st,
		redis:  rdb,
		signer: auth.NewSigner(cfg.JWTSecret),
		// 10 attempts, then one every 6 seconds per client IP.
		authLimiter: ratelimit.New(1.0/6, 10),
		hub:         realtime.NewHub(log),
		alertSender: &alerts.Sender{
			HTTP: netguard.NewClient(15*time.Second, cfg.ReplayAllowPrivateNetworks),
			SMTP: alerts.SMTPConfig{Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername,
				Password: cfg.SMTPPassword, From: cfg.SMTPFrom},
		},
		testLimiter: ratelimit.New(1.0/5, 2),
	}
}

// RunRealtime forwards Redis notifications to WebSocket clients until ctx ends.
func (s *Server) RunRealtime(ctx context.Context) {
	s.hub.Run(ctx, s.redis, redisx.ChannelEvents, redisx.ChannelReplays)
}

// Handler builds the Gin engine with all routes.
func (s *Server) Handler() (http.Handler, error) {
	// Routes are logged by our own structured logger; Gin's debug output is noise.
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	if err := r.SetTrustedProxies(s.cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.Use(httpx.RequestID(), httpx.Logger(s.log), httpx.Recovery(s.log), httpx.SecurityHeaders())
	r.NoRoute(func(c *gin.Context) { httpx.Error(c, http.StatusNotFound, "not_found", "Route not found") })

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", s.readyz)

	v1 := r.Group("/api/v1")
	v1.Use(s.originCheck())

	authGroup := v1.Group("/auth")
	authGroup.POST("/register", s.rateLimitByIP(), s.register)
	authGroup.POST("/login", s.rateLimitByIP(), s.login)
	authGroup.POST("/logout", s.logout)
	authGroup.GET("/me", s.authenticate(true), s.me)

	authed := v1.Group("", s.authenticate(false))
	authed.GET("/projects", s.listProjects)
	authed.POST("/projects", s.requireUser, s.createProject)

	project := authed.Group("/projects/:projectID", s.loadProject)
	project.GET("", s.getProject)
	project.PATCH("", s.requireUser, s.renameProject)
	project.DELETE("", s.requireUser, s.deleteProject)
	project.GET("/settings", s.getSettings)
	project.PUT("/settings", s.requireUser, s.updateSettings)
	project.GET("/api-keys", s.requireUser, s.listAPIKeys)
	project.POST("/api-keys", s.requireUser, s.createAPIKey)
	project.DELETE("/api-keys/:keyID", s.requireUser, s.revokeAPIKey)
	project.GET("/stats", s.projectStats)

	project.GET("/endpoints", s.listEndpoints)
	project.POST("/endpoints", s.createEndpoint)
	project.GET("/endpoints/:endpointID", s.getEndpoint)
	project.PATCH("/endpoints/:endpointID", s.updateEndpoint)
	project.DELETE("/endpoints/:endpointID", s.deleteEndpoint)
	project.PUT("/endpoints/:endpointID/schema", s.setEndpointSchema)
	project.GET("/endpoints/:endpointID/rules", s.listRules)
	project.PUT("/endpoints/:endpointID/rules", s.replaceRules)

	project.GET("/alerts", s.listAlerts)
	project.POST("/alerts", s.createAlert)
	project.PUT("/alerts/:alertID", s.updateAlert)
	project.DELETE("/alerts/:alertID", s.deleteAlert)
	project.POST("/alerts/:alertID/test", s.testAlert)
	project.GET("/alerts/:alertID/deliveries", s.listAlertDeliveries)

	project.GET("/events", s.listEvents)
	project.DELETE("/events", s.clearEvents)
	project.GET("/events/:eventID", s.getEvent)
	project.DELETE("/events/:eventID", s.deleteEvent)

	authed.GET("/ws", s.ws)

	return r, nil
}

func (s *Server) readyz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	checks := gin.H{"postgres": "ok", "redis": "ok"}
	status := http.StatusOK
	if err := s.store.Pool().Ping(ctx); err != nil {
		checks["postgres"] = err.Error()
		status = http.StatusServiceUnavailable
	}
	// Redis is degraded-but-ready: the API still serves without it.
	if err := s.redis.Ping(ctx).Err(); err != nil {
		checks["redis"] = err.Error()
	}
	c.JSON(status, checks)
}
