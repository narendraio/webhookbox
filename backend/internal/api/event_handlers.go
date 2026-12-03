package api

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

// eventJSON exposes the body both as base64 (always) and as text when it is valid UTF-8.
type eventJSON struct {
	store.Event
	EndpointName string  `json:"endpoint_name"`
	BodyBase64   string  `json:"body_base64"`
	BodyText     *string `json:"body_text"`
}

func toEventJSON(e store.Event, endpointName string) eventJSON {
	out := eventJSON{Event: e, EndpointName: endpointName, BodyBase64: base64.StdEncoding.EncodeToString(e.Body)}
	if utf8.Valid(e.Body) {
		t := string(e.Body)
		out.BodyText = &t
	}
	return out
}

var validMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true, "HEAD": true, "OPTIONS": true,
}

func parseEventFilter(c *gin.Context) (store.EventFilter, string) {
	f := store.EventFilter{Page: 1, PerPage: 50, Query: c.Query("q")}
	if v := c.Query("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100000 {
			return f, "page must be a positive integer"
		}
		f.Page = n
	}
	if v := c.Query("per_page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			return f, "per_page must be between 1 and 100"
		}
		f.PerPage = n
	}
	id, ok := optionalUUID(c.Query("endpoint_id"))
	if !ok {
		return f, "endpoint_id must be a UUID"
	}
	f.EndpointID = id
	if m := strings.ToUpper(c.Query("method")); m != "" {
		if !validMethods[m] {
			return f, "unsupported method filter"
		}
		f.Method = m
	}
	if st := c.Query("status"); st != "" {
		if len(st) == 3 && strings.HasSuffix(st, "xx") && st[0] >= '1' && st[0] <= '5' {
			f.StatusClass = int(st[0] - '0')
		} else if n, err := strconv.Atoi(st); err == nil && n >= 100 && n <= 599 {
			f.Status = n
		} else {
			return f, "status must be a code like 404 or a class like 5xx"
		}
	}
	for _, p := range []struct {
		key string
		dst **time.Time
	}{{"from", &f.From}, {"to", &f.To}} {
		if v := c.Query(p.key); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				return f, p.key + " must be an RFC 3339 timestamp"
			}
			*p.dst = &t
		}
	}
	switch c.Query("schema") {
	case "":
	case "invalid":
		f.SchemaInvalid = true
	default:
		return f, `schema filter must be "invalid"`
	}
	if len(f.Query) > 200 {
		return f, "q must be at most 200 characters"
	}
	return f, ""
}

func (s *Server) listEvents(c *gin.Context) {
	f, msg := parseEventFilter(c)
	if msg != "" {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	list, total, err := s.store.ListEvents(c.Request.Context(), getProject(c).ID, f)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "page": f.Page, "per_page": f.PerPage, "total": total})
}

func (s *Server) getEvent(c *gin.Context) {
	id, ok := parseUUIDParam(c, "eventID", "Event")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	project := getProject(c)
	ev, err := s.store.GetEvent(ctx, project.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Event not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	name := ""
	if ep, err := s.store.GetEndpoint(ctx, project.ID, ev.EndpointID); err == nil {
		name = ep.Name
	}
	c.JSON(http.StatusOK, toEventJSON(ev, name))
}

func (s *Server) deleteEvent(c *gin.Context) {
	id, ok := parseUUIDParam(c, "eventID", "Event")
	if !ok {
		return
	}
	err := s.store.DeleteEvent(c.Request.Context(), getProject(c).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Event not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// clearEvents deletes all project events, or only one endpoint's with ?endpoint_id=.
func (s *Server) clearEvents(c *gin.Context) {
	endpointID, ok := optionalUUID(c.Query("endpoint_id"))
	if !ok {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", "endpoint_id must be a UUID")
		return
	}
	n, err := s.store.ClearEvents(c.Request.Context(), getProject(c).ID, endpointID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": n})
}

func (s *Server) projectStats(c *gin.Context) {
	st, err := s.store.GetProjectStats(c.Request.Context(), getProject(c).ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}
