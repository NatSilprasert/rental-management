// Package rest is the workspace module's HTTP adapter: handlers, DTOs and the
// membership/permission middleware.
package rest

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	authrest "rental-management/backend/internal/modules/auth/adapter/rest"
	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
)

const membershipKey = "workspace.membership"

// LoadMembership resolves the :wid path param to the signed-in user's
// membership (404 if they aren't a member). Must run after auth.RequireAuth.
// Every /api/workspaces/:wid/... route — including other modules' — goes
// through this, so tenant access is enforced in one place.
func (h *Handler) LoadMembership() gin.HandlerFunc {
	return func(c *gin.Context) {
		wid, err := uuid.Parse(c.Param("wid"))
		if err != nil {
			_ = c.Error(apperr.NotFound("Workspace not found"))
			c.Abort()
			return
		}
		m, err := h.svc.GetMembership(c.Request.Context(), wid, authrest.CurrentUser(c).ID)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}
		c.Set(membershipKey, m)
		c.Next()
	}
}

// RequirePerm aborts with 403 unless the current member's role has p.
func RequirePerm(p entity.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !CurrentMember(c).Can(p) {
			_ = c.Error(apperr.Forbidden("You don't have permission to do this"))
			c.Abort()
			return
		}
		c.Next()
	}
}

// CurrentMember returns the membership set by LoadMembership.
func CurrentMember(c *gin.Context) *entity.Member {
	return c.MustGet(membershipKey).(*entity.Member)
}

// CurrentWorkspaceID is a shortcut for workspace-scoped handlers in other modules.
func CurrentWorkspaceID(c *gin.Context) uuid.UUID { return CurrentMember(c).WorkspaceID }
