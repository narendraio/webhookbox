// Package redisx creates the Redis client and holds shared channel/key names.
package redisx

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

const (
	// ChannelEvents carries event.created notifications from ingest to the API.
	ChannelEvents = "wb:events"
	// ChannelReplays carries replay status changes from the worker to the API.
	ChannelReplays = "wb:replays"
	// QueueReplays is a list of replay ids used as a low-latency wake-up signal.
	QueueReplays = "wb:queue:replays"
)

// New returns a Redis client. It does not fail when Redis is unreachable:
// every Redis use in WebhookBox is best-effort, so callers check errors per call.
func New(url string) (*redis.Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse REDIS_URL: %w", err)
	}
	return redis.NewClient(opts), nil
}

// Ping checks connectivity.
func Ping(ctx context.Context, c *redis.Client) error {
	return c.Ping(ctx).Err()
}
