package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 50 * time.Second
	sendBuffer = 256
)

// AccessFunc reports whether a client may subscribe to a project.
type AccessFunc func(ctx context.Context, projectID uuid.UUID) bool

// Hub fans Redis messages out to subscribed WebSocket clients.
type Hub struct {
	log     *slog.Logger
	mu      sync.RWMutex
	clients map[*Client]struct{}
}

// NewHub returns an empty hub.
func NewHub(log *slog.Logger) *Hub {
	return &Hub{log: log, clients: make(map[*Client]struct{})}
}

// Client is one WebSocket connection.
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	access   AccessFunc
	mu       sync.RWMutex
	projects map[uuid.UUID]bool
}

type clientMessage struct {
	Type      string    `json:"type"` // "subscribe" | "unsubscribe"
	ProjectID uuid.UUID `json:"project_id"`
}

// Serve runs the connection until it closes. access decides subscriptions.
func (h *Hub) Serve(ctx context.Context, conn *websocket.Conn, access AccessFunc) {
	c := &Client{hub: h, conn: conn, send: make(chan []byte, sendBuffer), access: access, projects: map[uuid.UUID]bool{}}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()

	go c.writeLoop()
	c.readLoop(ctx)

	// Leave the hub before closing send so Broadcast never writes to a closed channel.
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	close(c.send)
	conn.Close()
}

func (c *Client) readLoop(ctx context.Context) {
	c.conn.SetReadLimit(4096)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { return c.conn.SetReadDeadline(time.Now().Add(pongWait)) })
	for {
		var m clientMessage
		if err := c.conn.ReadJSON(&m); err != nil {
			return
		}
		switch m.Type {
		case "subscribe":
			ok := c.access(ctx, m.ProjectID)
			if ok {
				c.mu.Lock()
				c.projects[m.ProjectID] = true
				c.mu.Unlock()
			}
			c.reply(map[string]any{"type": "subscribed", "project_id": m.ProjectID, "ok": ok})
		case "unsubscribe":
			c.mu.Lock()
			delete(c.projects, m.ProjectID)
			c.mu.Unlock()
		}
	}
}

func (c *Client) reply(v any) {
	b, _ := json.Marshal(v)
	select {
	case c.send <- b:
	default:
	}
}

func (c *Client) writeLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Broadcast delivers raw to every client subscribed to projectID. Slow
// clients drop messages rather than block the hub.
func (h *Hub) Broadcast(projectID uuid.UUID, raw []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		c.mu.RLock()
		subscribed := c.projects[projectID]
		c.mu.RUnlock()
		if !subscribed {
			continue
		}
		select {
		case c.send <- raw:
		default:
			h.log.Warn("websocket client too slow, dropping message")
		}
	}
}

// Run subscribes to Redis channels and broadcasts until ctx is cancelled,
// reconnecting with backoff when Redis is unavailable.
func (h *Hub) Run(ctx context.Context, rdb *redis.Client, channels ...string) {
	// Hijacked WebSocket connections are not closed by http.Server.Shutdown.
	defer h.closeAll()
	backoff := time.Second
	for ctx.Err() == nil {
		sub := rdb.Subscribe(ctx, channels...)
		if _, err := sub.Receive(ctx); err != nil {
			_ = sub.Close()
			h.log.Warn("redis subscribe failed; realtime updates paused", "error", err, "retry_in", backoff)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, 30*time.Second)
			continue
		}
		backoff = time.Second
		h.log.Info("realtime subscribed", "channels", channels)
		ch := sub.Channel()
	loop:
		for {
			select {
			case <-ctx.Done():
				_ = sub.Close()
				return
			case m, ok := <-ch:
				if !ok {
					break loop
				}
				var env Message
				if err := json.Unmarshal([]byte(m.Payload), &env); err != nil {
					continue
				}
				h.Broadcast(env.ProjectID, []byte(m.Payload))
			}
		}
		_ = sub.Close()
	}
}

func (h *Hub) closeAll() {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		_ = c.conn.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseGoingAway, "server shutting down"), time.Now().Add(time.Second))
		_ = c.conn.Close()
	}
}
