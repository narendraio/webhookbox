package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/narendraio/webhookbox/backend/internal/auth"
	"github.com/narendraio/webhookbox/backend/internal/httpx"
	"github.com/narendraio/webhookbox/backend/internal/store"
)

const invitationTTL = 7 * 24 * time.Hour

type inviteRequest struct {
	Email string `json:"email" binding:"required,email,max=254"`
	Role  string `json:"role" binding:"required,oneof=editor viewer"`
}

type roleRequest struct {
	Role string `json:"role" binding:"required,oneof=owner editor viewer"`
}

func (s *Server) listMembers(c *gin.Context) {
	ctx := c.Request.Context()
	project := getProject(c)
	members, err := s.store.ListMembers(ctx, project.ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	out := gin.H{"members": members, "invitations": []store.Invitation{}}
	if getRole(c) == store.RoleOwner {
		inv, err := s.store.ListInvitations(ctx, project.ID)
		if err != nil {
			s.internalError(c, err)
			return
		}
		out["invitations"] = inv
	}
	c.JSON(http.StatusOK, out)
}

// inviteMember adds an existing user directly; otherwise it creates an
// invitation link the owner shares with the invitee.
func (s *Server) inviteMember(c *gin.Context) {
	var req inviteRequest
	if !bindJSON(c, &req) {
		return
	}
	ctx := c.Request.Context()
	project := getProject(c)
	email := normaliseEmail(req.Email)

	if user, err := s.store.GetUserByEmail(ctx, email); err == nil {
		err := s.store.AddMember(ctx, project.ID, user.ID, req.Role)
		if errors.Is(err, store.ErrConflict) {
			httpx.Error(c, http.StatusConflict, "already_member", "This user is already a member")
			return
		} else if err != nil {
			s.internalError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"added": true, "member": store.Member{
			UserID: user.ID, Email: user.Email, Name: user.Name, Role: req.Role, CreatedAt: time.Now().UTC(),
		}})
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		s.internalError(c, err)
		return
	}

	token, err := auth.RandomString(40)
	if err != nil {
		s.internalError(c, err)
		return
	}
	inv, err := s.store.CreateInvitation(ctx, project.ID, email, req.Role, getPrincipal(c).User.ID,
		auth.HashAPIKey(token), time.Now().Add(invitationTTL))
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"added":      false,
		"invitation": inv,
		"invite_url": s.cfg.DashboardOrigin + "/invite/" + token,
	})
}

func (s *Server) memberUserID(c *gin.Context) (uuid.UUID, bool) {
	return parseUUIDParam(c, "userID", "Member")
}

func (s *Server) updateMember(c *gin.Context) {
	userID, ok := s.memberUserID(c)
	if !ok {
		return
	}
	var req roleRequest
	if !bindJSON(c, &req) {
		return
	}
	s.memberResult(c, s.store.UpdateMemberRole(c.Request.Context(), getProject(c).ID, userID, req.Role), http.StatusOK)
}

// removeMember lets owners remove anyone and any member remove themselves (leave).
func (s *Server) removeMember(c *gin.Context) {
	userID, ok := s.memberUserID(c)
	if !ok {
		return
	}
	if getRole(c) != store.RoleOwner && userID != getPrincipal(c).User.ID {
		httpx.Error(c, http.StatusForbidden, "forbidden", "Only owners can remove other members")
		return
	}
	s.memberResult(c, s.store.RemoveMember(c.Request.Context(), getProject(c).ID, userID), http.StatusNoContent)
}

func (s *Server) memberResult(c *gin.Context, err error, okStatus int) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		httpx.Error(c, http.StatusNotFound, "not_found", "Member not found")
	case errors.Is(err, store.ErrLastOwner):
		httpx.Error(c, http.StatusConflict, "last_owner", err.Error())
	case err != nil:
		s.internalError(c, err)
	default:
		c.Status(okStatus)
	}
}

func (s *Server) revokeInvitation(c *gin.Context) {
	id, ok := parseUUIDParam(c, "invitationID", "Invitation")
	if !ok {
		return
	}
	err := s.store.DeleteInvitation(c.Request.Context(), getProject(c).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Invitation not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) getInvitation(c *gin.Context) {
	inv, err := s.store.GetInvitation(c.Request.Context(), auth.HashAPIKey(c.Param("token")))
	if errors.Is(err, store.ErrInvitationInvalid) {
		httpx.Error(c, http.StatusNotFound, "invitation_invalid", "This invitation is invalid or has expired")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	user := getPrincipal(c).User
	c.JSON(http.StatusOK, gin.H{"invitation": inv, "email_matches": inv.Email == user.Email})
}

func (s *Server) acceptInvitation(c *gin.Context) {
	user := getPrincipal(c).User
	inv, err := s.store.AcceptInvitation(c.Request.Context(), auth.HashAPIKey(c.Param("token")), *user)
	if errors.Is(err, store.ErrInvitationInvalid) {
		httpx.Error(c, http.StatusNotFound, "invitation_invalid",
			"This invitation is invalid, has expired, or was sent to a different email address")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	s.writeMeWith(c, *user, inv.ProjectID)
}

func (s *Server) writeMeWith(c *gin.Context, user store.User, projectID uuid.UUID) {
	projects, err := s.store.ListProjects(c.Request.Context(), user.ID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user, "projects": projects, "project_id": projectID})
}

// --- Event share links ---

type shareRequest struct {
	ExpiresInHours  int   `json:"expires_in_hours" binding:"required,oneof=1 24 168 720"`
	RedactSensitive *bool `json:"redact_sensitive"`
}

func (s *Server) createShare(c *gin.Context) {
	eventID, ok := parseUUIDParam(c, "eventID", "Event")
	if !ok {
		return
	}
	var req shareRequest
	if !bindJSON(c, &req) {
		return
	}
	token, err := auth.RandomString(40)
	if err != nil {
		s.internalError(c, err)
		return
	}
	redact := req.RedactSensitive == nil || *req.RedactSensitive
	sh, err := s.store.CreateShare(c.Request.Context(), getProject(c).ID, eventID, getPrincipal(c).User.ID,
		auth.HashAPIKey(token), time.Now().Add(time.Duration(req.ExpiresInHours)*time.Hour), redact)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Event not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"share": sh, "url": s.cfg.DashboardOrigin + "/share/" + token})
}

func (s *Server) listShares(c *gin.Context) {
	eventID, ok := parseUUIDParam(c, "eventID", "Event")
	if !ok {
		return
	}
	list, err := s.store.ListShares(c.Request.Context(), getProject(c).ID, eventID)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (s *Server) deleteShare(c *gin.Context) {
	id, ok := parseUUIDParam(c, "shareID", "Share")
	if !ok {
		return
	}
	err := s.store.DeleteShare(c.Request.Context(), getProject(c).ID, id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "Share link not found")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) rateLimitShared() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !s.shareLimit.Allow(c.ClientIP()) {
			httpx.Error(c, http.StatusTooManyRequests, "rate_limited", "Too many requests")
			return
		}
		c.Next()
	}
}

// sensitiveHeader matches headers that commonly carry credentials or signatures.
func sensitiveHeader(name string) bool {
	n := strings.ToLower(name)
	if n == "authorization" || n == "proxy-authorization" || n == "cookie" || n == "set-cookie" || n == "x-api-key" {
		return true
	}
	for _, part := range []string{"signature", "token", "secret", "password", "api-key", "apikey"} {
		if strings.Contains(n, part) {
			return true
		}
	}
	return false
}

// getSharedEvent serves a shared event without authentication. The source IP is
// never exposed; sensitive header values are masked unless the sharer opted out.
func (s *Server) getSharedEvent(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("X-Robots-Tag", "noindex")
	token := c.Param("token")
	if len(token) != 40 {
		httpx.Error(c, http.StatusNotFound, "not_found", "This link is invalid or has expired")
		return
	}
	shared, err := s.store.GetSharedEvent(c.Request.Context(), auth.HashAPIKey(token))
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(c, http.StatusNotFound, "not_found", "This link is invalid or has expired")
		return
	} else if err != nil {
		s.internalError(c, err)
		return
	}
	ev := shared.Event
	ev.SourceIP = ""
	redacted := []string{}
	if shared.RedactSensitive {
		h := make(map[string][]string, len(ev.Headers))
		for k, vs := range ev.Headers {
			if sensitiveHeader(k) {
				h[k] = []string{"[redacted]"}
				redacted = append(redacted, k)
			} else {
				h[k] = vs
			}
		}
		ev.Headers = h
	}
	out := toEventJSON(ev, shared.EndpointName)
	c.JSON(http.StatusOK, gin.H{
		"event":            out,
		"project_name":     shared.ProjectName,
		"expires_at":       shared.ExpiresAt,
		"redacted_headers": redacted,
	})
}
