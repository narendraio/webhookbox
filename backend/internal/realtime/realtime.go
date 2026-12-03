// Package realtime defines the messages sent between services over Redis
// pub/sub and the WebSocket hub that forwards them to clients.
package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/narendraio/webhookbox/backend/internal/redisx"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

// Message is the envelope published on Redis and sent to WebSocket clients.
type Message struct {
	Type      string          `json:"type"` // e.g. "event.created"
	ProjectID uuid.UUID       `json:"project_id"`
	Data      json.RawMessage `json:"data"`
}

// TypeEventCreated is sent when ingest stores a new event.
const TypeEventCreated = "event.created"

// PublishEvent announces a stored event. It is best-effort: failures are
// logged and never affect the caller, because the event is already persisted.
func PublishEvent(ctx context.Context, rdb *redis.Client, log *slog.Logger, ev store.EventSummary) {
	data, err := json.Marshal(ev)
	if err != nil {
		log.Error("marshal event summary", "error", err)
		return
	}
	msg, _ := json.Marshal(Message{Type: TypeEventCreated, ProjectID: ev.ProjectID, Data: data})
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	if err := rdb.Publish(ctx, redisx.ChannelEvents, msg).Err(); err != nil {
		log.Warn("publish event (realtime update skipped)", "event_id", ev.ID, "error", err)
	}
}
