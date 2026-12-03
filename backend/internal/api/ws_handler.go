package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// ws upgrades an authenticated request (session cookie or API key) to a
// WebSocket. Clients then send {"type":"subscribe","project_id":"…"}.
func (s *Server) ws(c *gin.Context) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 4096,
		// Browsers always send Origin; reject other sites to prevent cross-site
		// WebSocket hijacking. Non-browser clients (CLI) send none.
		CheckOrigin: func(r *http.Request) bool {
			o := r.Header.Get("Origin")
			return o == "" || o == s.cfg.DashboardOrigin
		},
	}
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return // Upgrade has already written an error response.
	}
	p := getPrincipal(c)
	access := func(ctx context.Context, projectID uuid.UUID) bool {
		if p.APIKey != nil {
			return p.APIKey.ProjectID == projectID
		}
		project, err := s.store.GetProject(ctx, projectID)
		return err == nil && project.OwnerID == p.User.ID
	}
	// The request context ends when the handler returns, so use a detached one.
	s.hub.Serve(context.WithoutCancel(c.Request.Context()), conn, access)
}
