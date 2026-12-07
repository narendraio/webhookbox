package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/narendraio/webhookbox/backend/internal/auth"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

type projectRequest struct {
	Name string `json:"name" binding:"required,min=1,max=100"`
}

type settingsRequest struct {
	RetentionDays int `json:"retention_days" binding:"required,min=1,max=365"`
}

type createAPIKeyRequest struct {
	Name          string `json:"name" binding:"required,min=1,max=100"`
	ExpiresInDays int    `json:"expires_in_days" binding:"min=0,max=3650"`
}

type createAPIKeyResponse struct {
	store.APIKey
	Key string `json:"key"`
}

func (s *Server) listProjects(c *gin.Context) {
	p := getPrincipal(c)
	if p.APIKey != nil {
		project, err := s.store.GetProject(c.Request.Context(), p.APIKey.ProjectID)
		if err != nil {
			s.internalError(c, err)
			return
		}
		project.Role = store.RoleEditor
		c.JSON(http.StatusOK, gin.H{"data": []store.Project{project}})
		return
	}
	projects, err := s.store.ListProjects(c.Request.Context(), p.User.ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": projects})
}

func (s *Server) createProject(c *gin.Context) {
	var req projectRequest
	if !bindJSON(c, &req) {
		return
	}
	project, err := s.store.CreateProject(c.Request.Context(), getPrincipal(c).User.ID,
		strings.TrimSpace(req.Name), s.cfg.DefaultRetentionDays)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, project)
}

func (s *Server) getProject(c *gin.Context) {
	c.JSON(http.StatusOK, getProject(c))
}

func (s *Server) renameProject(c *gin.Context) {
	var req projectRequest
	if !bindJSON(c, &req) {
		return
	}
	project, err := s.store.RenameProject(c.Request.Context(), getProject(c).ID, strings.TrimSpace(req.Name))
	if err != nil {
		s.internalError(c, err)
		return
	}
	project.Role = getRole(c)
	c.JSON(http.StatusOK, project)
}

func (s *Server) deleteProject(c *gin.Context) {
	ctx := c.Request.Context()
	projects, err := s.store.ListProjects(ctx, getPrincipal(c).User.ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	if len(projects) <= 1 {
		httpx.Error(c, http.StatusConflict, "last_project", "You cannot delete your only project")
		return
	}
	if err := s.store.DeleteProject(ctx, getProject(c).ID); err != nil {
		s.internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) getSettings(c *gin.Context) {
	settings, err := s.store.GetSettings(c.Request.Context(), getProject(c).ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (s *Server) updateSettings(c *gin.Context) {
	var req settingsRequest
	if !bindJSON(c, &req) {
		return
	}
	settings, err := s.store.UpdateSettings(c.Request.Context(), getProject(c).ID, req.RetentionDays)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (s *Server) listAPIKeys(c *gin.Context) {
	keys, err := s.store.ListAPIKeys(c.Request.Context(), getProject(c).ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": keys})
}

func (s *Server) createAPIKey(c *gin.Context) {
	var req createAPIKeyRequest
	if !bindJSON(c, &req) {
		return
	}
	key, prefix, hash, err := auth.NewAPIKey()
	if err != nil {
		s.internalError(c, err)
		return
	}
	var expiresAt *time.Time
	if req.ExpiresInDays > 0 {
		t := time.Now().Add(time.Duration(req.ExpiresInDays) * 24 * time.Hour)
		expiresAt = &t
	}
	stored, err := s.store.CreateAPIKey(c.Request.Context(), getProject(c).ID, getPrincipal(c).User.ID,
		strings.TrimSpace(req.Name), prefix, hash, expiresAt)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, createAPIKeyResponse{APIKey: stored, Key: key})
}

func (s *Server) revokeAPIKey(c *gin.Context) {
	keyID, ok := parseUUIDParam(c, "keyID", "API key")
	if !ok {
		return
	}
	err := s.store.RevokeAPIKey(c.Request.Context(), getProject(c).ID, keyID)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "API key not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
