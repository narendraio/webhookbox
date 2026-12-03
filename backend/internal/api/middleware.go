package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/narendraio/webhookbox/backend/internal/auth"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

const (
	ctxPrincipal = "principal"
	ctxProject   = "project"
	ctxRole      = "role"
)

// principal is the authenticated caller: a dashboard user or an API key.
type principal struct {
	User   *store.User
	APIKey *store.APIKey
}

func getPrincipal(c *gin.Context) *principal {
	p, _ := c.Get(ctxPrincipal)
	pr, _ := p.(*principal)
	return pr
}

func getProject(c *gin.Context) store.Project {
	p, _ := c.Get(ctxProject)
	return p.(store.Project)
}

// getRole is the caller's role in the loaded project. API keys act as editors.
func getRole(c *gin.Context) string { return c.GetString(ctxRole) }

// requireRole rejects callers below the given project role.
func (s *Server) requireRole(min string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if store.RoleRank(getRole(c)) < store.RoleRank(min) {
			httpx.Error(c, http.StatusForbidden, "forbidden", "Your role in this project does not allow this action")
			return
		}
		c.Next()
	}
}

// originCheck rejects cross-origin state-changing requests that rely on the
// session cookie. Requests authenticated with an Authorization header are not
// subject to CSRF and are exempt.
func (s *Server) originCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		if c.GetHeader("Authorization") != "" {
			c.Next()
			return
		}
		if origin := c.GetHeader("Origin"); origin != "" && origin != s.cfg.DashboardOrigin {
			httpx.Error(c, http.StatusForbidden, "bad_origin", "Cross-origin request rejected")
			return
		}
		if c.GetHeader("Sec-Fetch-Site") == "cross-site" {
			httpx.Error(c, http.StatusForbidden, "bad_origin", "Cross-site request rejected")
			return
		}
		c.Next()
	}
}

func (s *Server) rateLimitByIP() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.authLimiter.Allow(c.ClientIP()) {
			c.Header("Retry-After", "6")
			httpx.Error(c, http.StatusTooManyRequests, "rate_limited", "Too many attempts, try again shortly")
			return
		}
		c.Next()
	}
}

// authenticate resolves the caller from a Bearer API key or the session
// cookie. With userOnly, API keys are rejected.
func (s *Server) authenticate(userOnly bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if h := c.GetHeader("Authorization"); h != "" {
			token, ok := strings.CutPrefix(h, "Bearer ")
			if !ok || !auth.LooksLikeAPIKey(token) {
				httpx.Error(c, http.StatusUnauthorized, "unauthorized", "Invalid Authorization header")
				return
			}
			if userOnly {
				httpx.Error(c, http.StatusForbidden, "forbidden", "This route requires a user session")
				return
			}
			key, err := s.store.AuthenticateAPIKey(c.Request.Context(), auth.HashAPIKey(token))
			if errors.Is(err, store.ErrNotFound) {
				httpx.Error(c, http.StatusUnauthorized, "unauthorized", "Invalid or revoked API key")
				return
			} else if err != nil {
				s.internalError(c, err)
				return
			}
			c.Set(ctxPrincipal, &principal{APIKey: &key})
			c.Next()
			return
		}

		cookie, err := c.Cookie(sessionCookie)
		if err != nil || cookie == "" {
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
			return
		}
		userID, err := s.signer.Verify(cookie, auth.KindSession)
		if err != nil {
			s.clearSessionCookie(c)
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "Session expired")
			return
		}
		user, err := s.store.GetUserByID(c.Request.Context(), userID)
		if errors.Is(err, store.ErrNotFound) {
			s.clearSessionCookie(c)
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "Session expired")
			return
		} else if err != nil {
			s.internalError(c, err)
			return
		}
		c.Set(ctxPrincipal, &principal{User: &user})
		c.Next()
	}
}

// requireUser rejects API-key callers on routes that manage credentials or projects.
func (s *Server) requireUser(c *gin.Context) {
	if getPrincipal(c).User == nil {
		httpx.Error(c, http.StatusForbidden, "forbidden", "This route requires a user session")
		return
	}
	c.Next()
}

// loadProject loads :projectID and resolves the caller's role. Projects the
// caller cannot see are reported as not found.
func (s *Server) loadProject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("projectID"))
	if err != nil {
		httpx.Error(c, http.StatusNotFound, "not_found", "Project not found")
		return
	}
	ctx := c.Request.Context()
	p := getPrincipal(c)
	role := store.RoleEditor
	if p.APIKey != nil {
		if p.APIKey.ProjectID != id {
			httpx.Error(c, http.StatusNotFound, "not_found", "Project not found")
			return
		}
	} else {
		role, err = s.store.ProjectRole(ctx, id, p.User.ID)
		if errors.Is(err, store.ErrNotFound) {
			httpx.Error(c, http.StatusNotFound, "not_found", "Project not found")
			return
		} else if err != nil {
			s.internalError(c, err)
			return
		}
	}
	project, err := s.store.GetProject(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Project not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	project.Role = role
	c.Set(ctxProject, project)
	c.Set(ctxRole, role)
	c.Next()
}

func (s *Server) internalError(c *gin.Context, err error) {
	s.log.ErrorContext(c.Request.Context(), "internal error", "error", err, "request_id", c.GetString("request_id"))
	httpx.Error(c, http.StatusInternalServerError, "internal_error", "Internal server error")
}

// bindJSON decodes the body into dst and reports validation errors as 400.
func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		httpx.Error(c, http.StatusBadRequest, "invalid_request", validationMessage(err))
		return false
	}
	return true
}

func parseUUIDParam(c *gin.Context, name, what string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		httpx.Error(c, http.StatusNotFound, "not_found", what+" not found")
		return uuid.Nil, false
	}
	return id, true
}
