// Package ingest receives webhooks on endpoint URLs and stores them.
package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/narendraio/webhookbox/backend/internal/config"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/ratelimit"
	"github.com/narendraio/webhookbox/backend/internal/realtime"
	"github.com/narendraio/webhookbox/backend/internal/rules"
	"github.com/narendraio/webhookbox/backend/internal/schema"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

// cacheTTL bounds how long endpoint config changes take to reach ingest.
const cacheTTL = 5 * time.Second

// Service handles incoming webhooks.
type Service struct {
	cfg       *config.Config
	log       *slog.Logger
	store     *store.Store
	redis     *redis.Client
	endpoints *endpointCache
	perToken  *ratelimit.Keyed
	perIP     *ratelimit.Keyed
}

// New returns an ingest service.
func New(cfg *config.Config, log *slog.Logger, st *store.Store, rdb *redis.Client) *Service {
	return &Service{
		cfg:       cfg,
		log:       log,
		store:     st,
		redis:     rdb,
		endpoints: &endpointCache{entries: map[string]cachedEndpoint{}},
		perToken:  ratelimit.New(cfg.IngestRateLimitRPS, cfg.IngestRateLimitBurst),
		perIP:     ratelimit.New(cfg.IngestIPRateLimitRPS, int(cfg.IngestIPRateLimitRPS*2)),
	}
}

// Register mounts the capture routes on r.
func (s *Service) Register(r gin.IRoutes) {
	r.Any("/h/:token", s.capture)
	r.Any("/h/:token/*path", s.capture)
}

func (s *Service) capture(c *gin.Context) {
	start := time.Now()
	ctx := c.Request.Context()
	token := c.Param("token")

	if len(token) > 64 {
		httpx.Error(c, http.StatusNotFound, "not_found", "Unknown webhook endpoint")
		return
	}
	ep, endpointRules, endpointSchema, err := s.endpoints.get(ctx, s.store, token, s.log)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Unknown webhook endpoint")
		return
	} else if err != nil {
		s.log.Error("load endpoint", "error", err)
		httpx.Error(c, http.StatusServiceUnavailable, "unavailable", "Temporarily unavailable, retry later")
		return
	}
	if !ep.Enabled {
		httpx.Error(c, http.StatusGone, "endpoint_disabled", "This webhook endpoint is disabled")
		return
	}
	if !s.perIP.Allow(c.ClientIP()) || !s.perToken.Allow(token) {
		c.Header("Retry-After", "1")
		httpx.Error(c, http.StatusTooManyRequests, "rate_limited", "Too many requests")
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, s.cfg.IngestMaxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.Error(c, http.StatusRequestEntityTooLarge, "payload_too_large",
				"Request body exceeds "+strconv.FormatInt(s.cfg.IngestMaxBodyBytes, 10)+" bytes")
			return
		}
		httpx.Error(c, http.StatusBadRequest, "bad_request", "Could not read request body")
		return
	}

	path := c.Param("path")
	if path == "" {
		path = "/"
	}

	resp := Response{Status: ep.ResponseStatus, Headers: ep.ResponseHeaders, Body: ep.ResponseBody, DelayMS: ep.ResponseDelayMS}
	var matched *rules.Rule
	if len(endpointRules) > 0 {
		var count int64
		if rules.UsesCounter(endpointRules) {
			if count, err = s.store.NextRequestNumber(ctx, ep.ID); err != nil {
				s.log.Warn("request counter unavailable; every-Nth rules skipped", "endpoint_id", ep.ID, "error", err)
			}
		}
		matched = rules.Match(endpointRules, &rules.Request{
			Method: c.Request.Method, Path: path, Header: c.Request.Header, Query: c.Request.URL.Query(),
			Body: body, Count: count, Random: func() int { return rand.IntN(100) },
		})
		if matched != nil {
			resp = Response{Status: matched.ResponseStatus, Headers: matched.ResponseHeaders, Body: matched.ResponseBody, DelayMS: matched.ResponseDelayMS}
		}
	}
	ev := &store.Event{
		EndpointID:     ep.ID,
		ProjectID:      ep.ProjectID,
		Method:         c.Request.Method,
		Path:           path,
		Query:          c.Request.URL.Query(),
		Headers:        captureHeaders(c.Request),
		Body:           body,
		BodySize:       len(body),
		ContentType:    c.ContentType(),
		SourceIP:       c.ClientIP(),
		ResponseStatus: resp.Status,
		ReceivedAt:     start.UTC(),
	}
	if matched != nil {
		ev.MatchedRuleID, ev.MatchedRuleName = &matched.ID, &matched.Name
	}
	if endpointSchema != nil {
		valid, issues := endpointSchema.Validate(body)
		ev.SchemaValid = &valid
		if !valid {
			ev.SchemaErrors, _ = json.Marshal(issues)
		}
	}
	ev.DurationUS = time.Since(start).Microseconds()

	// Persist before acknowledging. If this fails the sender gets 503 and retries.
	insertCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	err = s.store.InsertEvent(insertCtx, ev)
	cancel()
	if err != nil {
		s.log.Error("persist event", "endpoint_id", ep.ID, "error", err)
		httpx.Error(c, http.StatusServiceUnavailable, "unavailable", "Could not store the request, retry later")
		return
	}

	summary := store.EventSummary{
		ID: ev.ID, EndpointID: ev.EndpointID, ProjectID: ev.ProjectID, EndpointName: ep.Name, Method: ev.Method,
		Path: ev.Path, BodySize: ev.BodySize, ContentType: ev.ContentType, SourceIP: ev.SourceIP,
		ResponseStatus: ev.ResponseStatus, DurationUS: ev.DurationUS, MatchedRuleName: ev.MatchedRuleName,
		SchemaValid: ev.SchemaValid, ReceivedAt: ev.ReceivedAt,
	}
	go realtime.PublishEvent(context.WithoutCancel(ctx), s.redis, s.log, summary)

	if resp.DelayMS > 0 {
		select {
		case <-time.After(time.Duration(resp.DelayMS) * time.Millisecond):
		case <-ctx.Done():
			return
		}
	}
	writeResponse(c, resp, ev.ID.String())
}

// Response is the simulated reply sent back to the webhook sender.
type Response struct {
	Status  int
	Headers map[string]string
	Body    string
	DelayMS int
}

func writeResponse(c *gin.Context, r Response, eventID string) {
	h := c.Writer.Header()
	for k, v := range r.Headers {
		h.Set(k, v)
	}
	if h.Get("Content-Type") == "" {
		h.Set("Content-Type", "text/plain; charset=utf-8")
	}
	h.Set("X-WebhookBox-Event-Id", eventID)
	c.Status(r.Status)
	if c.Request.Method != http.MethodHead && r.Status != http.StatusNoContent && r.Status != http.StatusNotModified {
		_, _ = c.Writer.WriteString(r.Body)
	}
}

// captureHeaders copies request headers, including Host which Go moves out of the map.
func captureHeaders(r *http.Request) map[string][]string {
	h := make(map[string][]string, len(r.Header)+1)
	for k, v := range r.Header {
		h[k] = v
	}
	if r.Host != "" {
		h["Host"] = []string{r.Host}
	}
	return h
}

type cachedEndpoint struct {
	ep      store.Endpoint
	rules   []rules.Rule
	schema  *schema.Compiled
	err     error
	expires time.Time
}

// endpointCache avoids a database round trip per webhook for hot endpoints.
type endpointCache struct {
	mu      sync.Mutex
	entries map[string]cachedEndpoint
}

func (ec *endpointCache) get(ctx context.Context, st *store.Store, token string, log *slog.Logger) (store.Endpoint, []rules.Rule, *schema.Compiled, error) {
	now := time.Now()
	ec.mu.Lock()
	if e, ok := ec.entries[token]; ok && now.Before(e.expires) {
		ec.mu.Unlock()
		return e.ep, e.rules, e.schema, e.err
	}
	ec.mu.Unlock()

	ep, err := st.GetEndpointByToken(ctx, token)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return ep, nil, nil, err // do not cache transient errors
	}
	var rs []rules.Rule
	var compiled *schema.Compiled
	if err == nil {
		if rs, err = st.ListRules(ctx, ep.ID); err != nil {
			return ep, nil, nil, err
		}
		if len(ep.JSONSchema) > 0 {
			var cerr error
			if compiled, cerr = schema.Compile(ep.JSONSchema); cerr != nil {
				log.Warn("stored schema does not compile; validation skipped", "endpoint_id", ep.ID, "error", cerr)
			}
		}
	}
	ec.mu.Lock()
	if len(ec.entries) > 10000 {
		for k, e := range ec.entries {
			if now.After(e.expires) {
				delete(ec.entries, k)
			}
		}
	}
	ec.entries[token] = cachedEndpoint{ep: ep, rules: rs, schema: compiled, err: err, expires: now.Add(cacheTTL)}
	ec.mu.Unlock()
	return ep, rs, compiled, err
}
