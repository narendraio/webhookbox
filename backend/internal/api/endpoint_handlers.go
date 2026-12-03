package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/narendraio/webhookbox/backend/internal/auth"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/schema"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

const (
	tokenLength        = 32 // base62 characters, ≈190 bits
	maxResponseBody    = 64 << 10
	maxResponseHeaders = 50
)

type endpointJSON struct {
	store.Endpoint
	URL string `json:"url"`
}

type endpointWithStatsJSON struct {
	store.EndpointWithStats
	URL string `json:"url"`
}

func (s *Server) endpointURL(token string) string { return s.cfg.IngestPublicURL + "/h/" + token }

type createEndpointRequest struct {
	Name string `json:"name" binding:"required,min=1,max=100"`
}

type updateEndpointRequest struct {
	Name            *string           `json:"name" binding:"omitempty,min=1,max=100"`
	Enabled         *bool             `json:"enabled"`
	ResponseStatus  *int              `json:"response_status" binding:"omitempty,min=100,max=599"`
	ResponseHeaders map[string]string `json:"response_headers"`
	ResponseBody    *string           `json:"response_body"`
	ResponseDelayMS *int              `json:"response_delay_ms" binding:"omitempty,min=0,max=30000"`
}

func (s *Server) listEndpoints(c *gin.Context) {
	list, err := s.store.ListEndpoints(c.Request.Context(), getProject(c).ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	out := make([]endpointWithStatsJSON, len(list))
	for i, e := range list {
		out[i] = endpointWithStatsJSON{EndpointWithStats: e, URL: s.endpointURL(e.Token)}
	}
	c.JSON(http.StatusOK, gin.H{"data": out})
}

func (s *Server) createEndpoint(c *gin.Context) {
	var req createEndpointRequest
	if !bindJSON(c, &req) {
		return
	}
	token, err := auth.RandomString(tokenLength)
	if err != nil {
		s.internalError(c, err)
		return
	}
	ep, err := s.store.CreateEndpoint(c.Request.Context(), getProject(c).ID, strings.TrimSpace(req.Name), token)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, endpointJSON{Endpoint: ep, URL: s.endpointURL(ep.Token)})
}

func (s *Server) loadEndpoint(c *gin.Context) (store.Endpoint, bool) {
	id, ok := parseUUIDParam(c, "endpointID", "Endpoint")
	if !ok {
		return store.Endpoint{}, false
	}
	ep, err := s.store.GetEndpoint(c.Request.Context(), getProject(c).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Endpoint not found")
		return ep, false
	} else if err != nil {
		s.internalError(c, err)
		return ep, false
	}
	return ep, true
}

func (s *Server) getEndpoint(c *gin.Context) {
	ep, ok := s.loadEndpoint(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, endpointJSON{Endpoint: ep, URL: s.endpointURL(ep.Token)})
}

func (s *Server) updateEndpoint(c *gin.Context) {
	id, ok := parseUUIDParam(c, "endpointID", "Endpoint")
	if !ok {
		return
	}
	var req updateEndpointRequest
	if !bindJSON(c, &req) {
		return
	}
	if msg := validateResponseConfig(req.ResponseHeaders, req.ResponseBody); msg != "" {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	if req.Name != nil {
		n := strings.TrimSpace(*req.Name)
		req.Name = &n
	}
	ep, err := s.store.UpdateEndpoint(c.Request.Context(), getProject(c).ID, id, store.EndpointUpdate{
		Name: req.Name, Enabled: req.Enabled, ResponseStatus: req.ResponseStatus,
		ResponseHeaders: req.ResponseHeaders, ResponseBody: req.ResponseBody, ResponseDelayMS: req.ResponseDelayMS,
	})
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Endpoint not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, endpointJSON{Endpoint: ep, URL: s.endpointURL(ep.Token)})
}

func (s *Server) deleteEndpoint(c *gin.Context) {
	id, ok := parseUUIDParam(c, "endpointID", "Endpoint")
	if !ok {
		return
	}
	err := s.store.DeleteEndpoint(c.Request.Context(), getProject(c).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Endpoint not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// validateResponseConfig checks user-supplied response headers and body.
func validateResponseConfig(headers map[string]string, body *string) string {
	if len(headers) > maxResponseHeaders {
		return "too many response headers"
	}
	for k, v := range headers {
		if !validHeaderName(k) {
			return "invalid response header name: " + k
		}
		if strings.ContainsAny(v, "\r\n") || len(v) > 4096 {
			return "invalid value for response header " + k
		}
	}
	if body != nil && len(*body) > maxResponseBody {
		return "response body must be at most 64 KiB"
	}
	return ""
}

func validHeaderName(name string) bool {
	if name == "" || len(name) > 128 {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", r)) {
			return false
		}
	}
	return true
}

func optionalUUID(s string) (*uuid.UUID, bool) {
	if s == "" {
		return nil, true
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil, false
	}
	return &id, true
}

type schemaRequest struct {
	Schema json.RawMessage `json:"schema"`
}

// setEndpointSchema saves a JSON Schema for the endpoint; null removes it.
func (s *Server) setEndpointSchema(c *gin.Context) {
	id, ok := parseUUIDParam(c, "endpointID", "Endpoint")
	if !ok {
		return
	}
	var req schemaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", validationMessage(err))
		return
	}
	raw := req.Schema
	if len(raw) == 0 || string(raw) == "null" {
		raw = nil
	} else if _, err := schema.Compile(raw); err != nil {
		httpx.Error(c, http.StatusBadRequest, "invalid_schema", err.Error())
		return
	}
	ep, err := s.store.SetEndpointSchema(c.Request.Context(), getProject(c).ID, id, raw)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Endpoint not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, endpointJSON{Endpoint: ep, URL: s.endpointURL(ep.Token)})
}
