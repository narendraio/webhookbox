package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/webhookbox/webhookbox/backend/internal/auth"
	"github.com/webhookbox/webhookbox/backend/internal/httpx"
	"github.com/webhookbox/webhookbox/backend/internal/store"
)

type registerRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Name     string `json:"name" binding:"max=100"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,max=254"`
	Password string `json:"password" binding:"required,max=72"`
}

type meResponse struct {
	User     store.User      `json:"user"`
	Projects []store.Project `json:"projects"`
}

func normaliseEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func (s *Server) register(c *gin.Context) {
	if !s.cfg.AllowRegistration {
		httpx.Error(c, http.StatusForbidden, "registration_disabled", "Registration is disabled on this server")
		return
	}
	var req registerRequest
	if !bindJSON(c, &req) {
		return
	}
	if len(req.Password) > 72 { // bcrypt limit is in bytes, the binding counts characters
		httpx.Error(c, http.StatusBadRequest, "invalid_request", "password must be at most 72 bytes")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		s.internalError(c, err)
		return
	}
	user, project, err := s.store.CreateUserWithProject(c.Request.Context(),
		normaliseEmail(req.Email), strings.TrimSpace(req.Name), hash, "Default project", s.cfg.DefaultRetentionDays)
	if errors.Is(err, store.ErrConflict) {
		httpx.Error(c, http.StatusConflict, "email_taken", "An account with this email already exists")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	if !s.setSessionCookie(c, user) {
		return
	}
	c.JSON(http.StatusCreated, meResponse{User: user, Projects: []store.Project{project}})
}

func (s *Server) login(c *gin.Context) {
	var req loginRequest
	if !bindJSON(c, &req) {
		return
	}
	user, err := s.store.GetUserByEmail(c.Request.Context(), normaliseEmail(req.Email))
	if errors.Is(err, store.ErrNotFound) {
		auth.BurnPasswordCheck(req.Password)
		httpx.Error(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		httpx.Error(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password")
		return
	}
	if !s.setSessionCookie(c, user) {
		return
	}
	s.writeMe(c, user)
}

func (s *Server) logout(c *gin.Context) {
	s.clearSessionCookie(c)
	c.Status(http.StatusNoContent)
}

func (s *Server) me(c *gin.Context) {
	s.writeMe(c, *getPrincipal(c).User)
}

func (s *Server) writeMe(c *gin.Context, user store.User) {
	projects, err := s.store.ListProjects(c.Request.Context(), user.ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, meResponse{User: user, Projects: projects})
}

func (s *Server) setSessionCookie(c *gin.Context, user store.User) bool {
	token, err := s.signer.Issue(user.ID, auth.KindSession, s.cfg.SessionTTL)
	if err != nil {
		s.internalError(c, err)
		return false
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(s.cfg.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	return true
}

func (s *Server) clearSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
