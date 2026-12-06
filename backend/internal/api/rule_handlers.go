package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/rules"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

type rulesRequest struct {
	Rules []rules.Rule `json:"rules"`
}

func (s *Server) listRules(c *gin.Context) {
	ep, ok := s.loadEndpoint(c)
	if !ok {
		return
	}
	list, err := s.store.ListRules(c.Request.Context(), ep.ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

// replaceRules saves the full ordered rule list for an endpoint.
func (s *Server) replaceRules(c *gin.Context) {
	ep, ok := s.loadEndpoint(c)
	if !ok {
		return
	}
	var req rulesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", validationMessage(err))
		return
	}
	for i := range req.Rules {
		r := &req.Rules[i]
		r.Name = strings.TrimSpace(r.Name)
		if r.MatchMode == "" {
			r.MatchMode = "all"
		}
		if r.Conditions == nil {
			r.Conditions = []rules.Condition{}
		}
		for j := range r.Conditions {
			if r.Conditions[j].Field == rules.FieldMethod {
				r.Conditions[j].Value = strings.ToUpper(r.Conditions[j].Value)
			}
		}
	}
	if msg := rules.Validate(req.Rules); msg != "" {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", msg)
		return
	}
	for _, r := range req.Rules {
		if msg := validateResponseConfig(r.ResponseHeaders, &r.ResponseBody); msg != "" {
			httpx.Error(c, http.StatusBadRequest, "invalid_request", r.Name+": "+msg)
			return
		}
	}
	list, err := s.store.ReplaceRules(c.Request.Context(), getProject(c).ID, ep.ID, req.Rules)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Endpoint not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}
