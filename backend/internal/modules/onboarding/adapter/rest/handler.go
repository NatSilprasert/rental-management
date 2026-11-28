// Package rest is the onboarding module's HTTP adapter.
package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	authrest "rental-management/backend/internal/modules/auth/adapter/rest"
	"rental-management/backend/internal/modules/onboarding/entity"
	"rental-management/backend/internal/modules/onboarding/port"
	workspacerest "rental-management/backend/internal/modules/workspace/adapter/rest"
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
	rt.Authed.POST("/onboarding/complete", h.Complete)
}

// Complete godoc
//
//	@Summary		Finish onboarding
//	@Description	Creates the first workspace, its invitations and the referral answer, and marks the user registered.
//	@ID				completeOnboarding
//	@Tags			onboarding
//	@Accept			json
//	@Produce		json
//	@Param			body	body		CompleteOnboardingRequest	true	"Everything filled in"
//	@Success		201		{object}	OnboardingResultResponse
//	@Failure		400		{object}	httpx.ErrorResponse
//	@Failure		409		{object}	httpx.ErrorResponse
//	@Router			/api/onboarding/complete [post]
func (h *Handler) Complete(c *gin.Context) {
	var req CompleteOnboardingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	setup := entity.Setup{WorkspaceName: req.WorkspaceName, Source: req.Source, SourceDetail: req.SourceDetail}
	for _, i := range req.Invitations {
		setup.Invites = append(setup.Invites, entity.Invite{Email: i.Email, Role: i.Role})
	}

	result, err := h.svc.CompleteOnboarding(c.Request.Context(), authrest.CurrentUser(c).ID, setup)
	if err != nil {
		_ = c.Error(err)
		return
	}

	res := OnboardingResultResponse{
		WorkspaceID: result.Membership.WorkspaceID.String(),
		Invitations: make([]OnboardingLinkItem, len(result.Invites)),
	}
	for i, sent := range result.Invites {
		res.Invitations[i] = OnboardingLinkItem{
			Email:     sent.Invitation.Email,
			Role:      sent.Invitation.Role,
			InviteURL: workspacerest.InviteURL(h.frontendURL, sent.Token),
		}
	}
	c.JSON(http.StatusCreated, res)
}
