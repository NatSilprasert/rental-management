package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	authrest "rental-management/backend/internal/modules/auth/adapter/rest"
	"rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/modules/workspace/port"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/httpx"
)

type Handler struct {
	svc         port.UseCase
	frontendURL string
}

func NewHandler(svc port.UseCase, frontendURL string) *Handler {
	return &Handler{svc: svc, frontendURL: frontendURL}
}

func (h *Handler) RegisterRoutes(rt httpx.Routes) {
	// signed in, not yet inside a workspace
	rt.Authed.GET("/workspaces", h.List)
	rt.Authed.POST("/workspaces", h.Create)
	rt.Authed.GET("/invitations/:token", h.PreviewInvitation)
	rt.Authed.POST("/invitations/:token/accept", h.AcceptInvitation)

	// /api/workspaces/:wid/...
	ws := rt.Workspace
	ws.GET("", RequirePerm(entity.PermWorkspaceRead), h.Get)
	ws.PATCH("", RequirePerm(entity.PermWorkspaceUpdate), h.Update)
	ws.DELETE("", RequirePerm(entity.PermWorkspaceDelete), h.Delete)

	ws.GET("/members", RequirePerm(entity.PermWorkspaceRead), h.ListMembers)
	ws.PATCH("/members/:uid", RequirePerm(entity.PermMembersManage), h.UpdateMember)
	ws.DELETE("/members/:uid", h.RemoveMember) // rules (incl. leaving) checked in the service

	ws.GET("/invitations", RequirePerm(entity.PermMembersManage), h.ListInvitations)
	ws.POST("/invitations", RequirePerm(entity.PermMembersManage), h.CreateInvitation)
	ws.PATCH("/invitations/:iid", RequirePerm(entity.PermMembersManage), h.UpdateInvitation)
	ws.DELETE("/invitations/:iid", RequirePerm(entity.PermMembersManage), h.RevokeInvitation)
}

// List godoc
//
//	@Summary	List my workspaces
//	@ID			listWorkspaces
//	@Tags		workspaces
//	@Produce	json
//	@Success	200	{array}		MyWorkspaceResponse
//	@Failure	401	{object}	httpx.ErrorResponse
//	@Router		/api/workspaces [get]
func (h *Handler) List(c *gin.Context) {
	ms, err := h.svc.ListWorkspaces(c.Request.Context(), authrest.CurrentUser(c).ID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapSlice(ms, toMyWorkspaceResponse))
}

// Create godoc
//
//	@Summary	Create a workspace (you become its owner)
//	@ID			createWorkspace
//	@Tags		workspaces
//	@Accept		json
//	@Produce	json
//	@Param		body	body		CreateWorkspaceRequest	true	"Workspace"
//	@Success	201		{object}	MyWorkspaceResponse
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateWorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	m, err := h.svc.CreateWorkspace(c.Request.Context(), authrest.CurrentUser(c), req.Name)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toMyWorkspaceResponse(m))
}

// Get godoc
//
//	@Summary	Get a workspace with my role and permissions
//	@ID			getWorkspace
//	@Tags		workspaces
//	@Produce	json
//	@Param		wid	path		string	true	"Workspace ID"
//	@Success	200	{object}	MyWorkspaceResponse
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid} [get]
func (h *Handler) Get(c *gin.Context) {
	c.JSON(http.StatusOK, toMyWorkspaceResponse(CurrentMember(c)))
}

// Update godoc
//
//	@Summary	Rename a workspace
//	@ID			updateWorkspace
//	@Tags		workspaces
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string					true	"Workspace ID"
//	@Param		body	body		UpdateWorkspaceRequest	true	"Changes"
//	@Success	200		{object}	MyWorkspaceResponse
//	@Failure	403		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid} [patch]
func (h *Handler) Update(c *gin.Context) {
	var req UpdateWorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	m := CurrentMember(c)
	w, err := h.svc.RenameWorkspace(c.Request.Context(), m.WorkspaceID, req.Name)
	if err != nil {
		_ = c.Error(err)
		return
	}
	updated := *m
	updated.Workspace = *w
	c.JSON(http.StatusOK, toMyWorkspaceResponse(&updated))
}

// Delete godoc
//
//	@Summary	Delete a workspace (owner only)
//	@ID			deleteWorkspace
//	@Tags		workspaces
//	@Param		wid	path	string	true	"Workspace ID"
//	@Success	204
//	@Failure	403	{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid} [delete]
func (h *Handler) Delete(c *gin.Context) {
	if err := h.svc.DeleteWorkspace(c.Request.Context(), CurrentWorkspaceID(c)); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ListMembers godoc
//
//	@Summary	List members
//	@ID			listMembers
//	@Tags		members
//	@Produce	json
//	@Param		wid	path	string	true	"Workspace ID"
//	@Success	200	{array}	MemberResponse
//	@Router		/api/workspaces/{wid}/members [get]
func (h *Handler) ListMembers(c *gin.Context) {
	ms, err := h.svc.ListMembers(c.Request.Context(), CurrentWorkspaceID(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapSlice(ms, toMemberResponse))
}

// UpdateMember godoc
//
//	@Summary	Change a member's role
//	@ID			updateMember
//	@Tags		members
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string				true	"Workspace ID"
//	@Param		uid		path		string				true	"User ID"
//	@Param		body	body		UpdateMemberRequest	true	"New role"
//	@Success	200		{object}	MemberResponse
//	@Failure	403		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/members/{uid} [patch]
func (h *Handler) UpdateMember(c *gin.Context) {
	uid, ok := parseID(c, "uid", "Member not found")
	if !ok {
		return
	}
	var req UpdateMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	m, err := h.svc.ChangeMemberRole(c.Request.Context(), CurrentMember(c), uid, req.Role)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toMemberResponse(m))
}

// RemoveMember godoc
//
//	@Summary		Remove a member, or leave (use your own user ID)
//	@ID			removeMember
//	@Tags			members
//	@Param			wid	path	string	true	"Workspace ID"
//	@Param			uid	path	string	true	"User ID"
//	@Success		204
//	@Failure		403	{object}	httpx.ErrorResponse
//	@Router			/api/workspaces/{wid}/members/{uid} [delete]
func (h *Handler) RemoveMember(c *gin.Context) {
	uid, ok := parseID(c, "uid", "Member not found")
	if !ok {
		return
	}
	if err := h.svc.RemoveMember(c.Request.Context(), CurrentMember(c), uid); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ListInvitations godoc
//
//	@Summary	List pending invitations
//	@ID			listInvitations
//	@Tags		invitations
//	@Produce	json
//	@Param		wid	path	string	true	"Workspace ID"
//	@Success	200	{array}	InvitationResponse
//	@Router		/api/workspaces/{wid}/invitations [get]
func (h *Handler) ListInvitations(c *gin.Context) {
	invs, err := h.svc.ListInvitations(c.Request.Context(), CurrentWorkspaceID(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapSlice(invs, toInvitationResponse))
}

// CreateInvitation godoc
//
//	@Summary		Invite someone by email
//	@ID			createInvitation
//	@Description	Returns a one-time invite link to share (email delivery comes later).
//	@Tags			invitations
//	@Accept			json
//	@Produce		json
//	@Param			wid		path		string					true	"Workspace ID"
//	@Param			body	body		CreateInvitationRequest	true	"Invitation"
//	@Success		201		{object}	CreatedInvitationResponse
//	@Failure		409		{object}	httpx.ErrorResponse
//	@Router			/api/workspaces/{wid}/invitations [post]
func (h *Handler) CreateInvitation(c *gin.Context) {
	var req CreateInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	raw, inv, err := h.svc.CreateInvitation(c.Request.Context(), CurrentMember(c), req.Email, req.Role)
	if err != nil {
		_ = c.Error(err)
		return
	}
	inv.InvitedBy = *authrest.CurrentUser(c)
	c.JSON(http.StatusCreated, CreatedInvitationResponse{
		InvitationResponse: toInvitationResponse(inv),
		InviteURL:          InviteURL(h.frontendURL, raw),
	})
}

// UpdateInvitation godoc
//
//	@Summary	Change the role of a pending invitation
//	@ID			updateInvitation
//	@Tags		invitations
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string					true	"Workspace ID"
//	@Param		iid		path		string					true	"Invitation ID"
//	@Param		body	body		UpdateInvitationRequest	true	"New role"
//	@Success	200		{object}	InvitationResponse
//	@Failure	403		{object}	httpx.ErrorResponse
//	@Failure	404		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/invitations/{iid} [patch]
func (h *Handler) UpdateInvitation(c *gin.Context) {
	iid, ok := parseID(c, "iid", "Invitation not found")
	if !ok {
		return
	}
	var req UpdateInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	inv, err := h.svc.ChangeInvitationRole(c.Request.Context(), CurrentMember(c), iid, req.Role)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toInvitationResponse(inv))
}

// RevokeInvitation godoc
//
//	@Summary	Revoke a pending invitation
//	@ID			revokeInvitation
//	@Tags		invitations
//	@Param		wid	path	string	true	"Workspace ID"
//	@Param		iid	path	string	true	"Invitation ID"
//	@Success	204
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/invitations/{iid} [delete]
func (h *Handler) RevokeInvitation(c *gin.Context) {
	iid, ok := parseID(c, "iid", "Invitation not found")
	if !ok {
		return
	}
	if err := h.svc.RevokeInvitation(c.Request.Context(), CurrentWorkspaceID(c), iid); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// PreviewInvitation godoc
//
//	@Summary	View an invitation before accepting
//	@ID			previewInvitation
//	@Tags		invitations
//	@Produce	json
//	@Param		token	path		string	true	"Invitation token from the link"
//	@Success	200		{object}	InvitationPreviewResponse
//	@Failure	404		{object}	httpx.ErrorResponse
//	@Router		/api/invitations/{token} [get]
func (h *Handler) PreviewInvitation(c *gin.Context) {
	inv, status, err := h.svc.PreviewInvitation(c.Request.Context(), c.Param("token"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, InvitationPreviewResponse{
		WorkspaceName: inv.Workspace.Name,
		Email:         inv.Email,
		Role:          inv.Role,
		InvitedBy:     toInvitationResponse(inv).InvitedBy,
		Status:        status,
		EmailMatches:  inv.IsFor(authrest.CurrentUser(c).Email),
	})
}

// AcceptInvitation godoc
//
//	@Summary	Accept an invitation
//	@ID			acceptInvitation
//	@Tags		invitations
//	@Produce	json
//	@Param		token	path		string	true	"Invitation token from the link"
//	@Success	200		{object}	MyWorkspaceResponse
//	@Failure	403		{object}	httpx.ErrorResponse
//	@Failure	409		{object}	httpx.ErrorResponse
//	@Router		/api/invitations/{token}/accept [post]
func (h *Handler) AcceptInvitation(c *gin.Context) {
	m, err := h.svc.AcceptInvitation(c.Request.Context(), c.Param("token"), authrest.CurrentUser(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toMyWorkspaceResponse(m))
}

func parseID(c *gin.Context, param, notFoundMsg string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(param))
	if err != nil {
		_ = c.Error(apperr.NotFound(notFoundMsg))
		return uuid.Nil, false
	}
	return id, true
}

// InviteURL is the link an invitee opens; the frontend serves it.
func InviteURL(frontendURL, token string) string { return frontendURL + "/invite/" + token }
