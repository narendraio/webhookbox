package api

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/narendraio/webhookbox/backend/internal/alerts"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/netguard"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

type alertRequest struct {
	EndpointID      string `json:"endpoint_id"`
	Name            string `json:"name" binding:"required,min=1,max=100"`
	Enabled         *bool  `json:"enabled"`
	Trigger         string `json:"trigger" binding:"required,oneof=event status_class silence"`
	StatusClass     *int   `json:"status_class"`
	SilenceMinutes  *int   `json:"silence_minutes"`
	Channel         string `json:"channel" binding:"required,oneof=slack discord webhook email"`
	Target          string `json:"target" binding:"required,max=2048"`
	CooldownMinutes *int   `json:"cooldown_minutes"`
}

type alertJSON struct {
	store.AlertRule
	EmailAvailable bool `json:"email_available"`
}

func (s *Server) alertInput(c *gin.Context) (store.AlertInput, bool) {
	var req alertRequest
	if !bindJSON(c, &req) {
		return store.AlertInput{}, false
	}
	fail := func(msg string) (store.AlertInput, bool) {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", msg)
		return store.AlertInput{}, false
	}
	endpointID, ok := optionalUUID(req.EndpointID)
	if !ok {
		return fail("endpoint_id must be a UUID")
	}
	in := store.AlertInput{
		EndpointID: endpointID, Name: strings.TrimSpace(req.Name), Enabled: req.Enabled == nil || *req.Enabled,
		Trigger: req.Trigger, Channel: req.Channel, Target: strings.TrimSpace(req.Target), CooldownMinutes: 5,
	}
	if req.CooldownMinutes != nil {
		if *req.CooldownMinutes < 0 || *req.CooldownMinutes > 1440 {
			return fail("cooldown_minutes must be between 0 and 1440")
		}
		in.CooldownMinutes = *req.CooldownMinutes
	}
	switch req.Trigger {
	case "status_class":
		if req.StatusClass == nil || (*req.StatusClass != 4 && *req.StatusClass != 5) {
			return fail("status_class must be 4 or 5")
		}
		in.StatusClass = req.StatusClass
	case "silence":
		if req.SilenceMinutes == nil || *req.SilenceMinutes < 1 || *req.SilenceMinutes > 10080 {
			return fail("silence_minutes must be between 1 and 10080")
		}
		in.SilenceMinutes = req.SilenceMinutes
	}
	if in.Channel == "email" {
		if _, err := mail.ParseAddress(in.Target); err != nil || strings.ContainsAny(in.Target, "\r\n") {
			return fail("target must be an email address")
		}
	} else if err := netguard.ValidateURL(in.Target); err != nil {
		return fail("target URL " + err.Error())
	}
	return in, true
}

func (s *Server) toAlertJSON(a store.AlertRule) alertJSON {
	return alertJSON{AlertRule: a, EmailAvailable: s.cfg.SMTPHost != ""}
}

func (s *Server) listAlerts(c *gin.Context) {
	list, err := s.store.ListAlerts(c.Request.Context(), getProject(c).ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	out := make([]alertJSON, len(list))
	for i, a := range list {
		out[i] = s.toAlertJSON(a)
	}
	c.JSON(http.StatusOK, gin.H{"data": out, "email_available": s.cfg.SMTPHost != ""})
}

func (s *Server) createAlert(c *gin.Context) {
	in, ok := s.alertInput(c)
	if !ok {
		return
	}
	a, err := s.store.CreateAlert(c.Request.Context(), getProject(c).ID, in)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", "endpoint_id does not belong to this project")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, s.toAlertJSON(a))
}

func (s *Server) updateAlert(c *gin.Context) {
	id, ok := parseUUIDParam(c, "alertID", "Alert")
	if !ok {
		return
	}
	in, ok := s.alertInput(c)
	if !ok {
		return
	}
	a, err := s.store.UpdateAlert(c.Request.Context(), getProject(c).ID, id, in)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Alert not found (or endpoint not in this project)")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, s.toAlertJSON(a))
}

func (s *Server) deleteAlert(c *gin.Context) {
	id, ok := parseUUIDParam(c, "alertID", "Alert")
	if !ok {
		return
	}
	err := s.store.DeleteAlert(c.Request.Context(), getProject(c).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Alert not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) loadAlert(c *gin.Context) (store.AlertRule, bool) {
	id, ok := parseUUIDParam(c, "alertID", "Alert")
	if !ok {
		return store.AlertRule{}, false
	}
	a, err := s.store.GetAlert(c.Request.Context(), getProject(c).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Alert not found")
		return a, false
	} else if err != nil {
		s.internalError(c, err)
		return a, false
	}
	return a, true
}

func (s *Server) listAlertDeliveries(c *gin.Context) {
	a, ok := s.loadAlert(c)
	if !ok {
		return
	}
	list, err := s.store.ListDeliveries(c.Request.Context(), a.ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

// testAlert sends a test notification immediately and reports the outcome.
func (s *Server) testAlert(c *gin.Context) {
	a, ok := s.loadAlert(c)
	if !ok {
		return
	}
	if !s.testLimiter.Allow(a.ID.String()) {
		httpx.Error(c, http.StatusTooManyRequests, "rate_limited", "Wait a few seconds before sending another test")
		return
	}
	ctx := c.Request.Context()
	scope, project, err := alerts.ScopeNames(ctx, s.store, a)
	if err != nil {
		s.internalError(c, err)
		return
	}
	n := alerts.TestNotification(a, scope, project, s.cfg.DashboardOrigin)
	sendErr := s.alertSender.Send(ctx, n)
	var errText *string
	if sendErr != nil {
		msg := sendErr.Error()
		if netguard.Check(sendErr) {
			msg = "the target resolves to a private or internal address, which is blocked"
		}
		errText = &msg
	}
	if err := s.store.RecordDelivery(ctx, a.ID, sendErr == nil, n.Title, errText, true); err != nil {
		s.internalError(c, err)
		return
	}
	if sendErr != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "error": *errText})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "sent_at": time.Now().UTC()})
}
