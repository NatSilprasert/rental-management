// Package rest is the onboarding module's HTTP adapter.
package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	authrest "rental-management/backend/internal/modules/auth/adapter/rest"
	"rental-management/backend/internal/modules/onboarding/port"
	"rental-management/backend/internal/platform/httpx"
)

type Handler struct{ svc port.UseCase }

func NewHandler(svc port.UseCase) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rt httpx.Routes) {
	rt.Authed.PUT("/me/referral", h.SaveReferral)
}

// SaveReferral godoc
//
//	@Summary	Save how I heard about Rentique
//	@ID			saveReferral
//	@Tags		onboarding
//	@Accept		json
//	@Param		body	body	SaveReferralRequest	true	"Answer"
//	@Success	204
//	@Failure	400	{object}	httpx.ErrorResponse
//	@Failure	401	{object}	httpx.ErrorResponse
//	@Router		/api/me/referral [put]
func (h *Handler) SaveReferral(c *gin.Context) {
	var req SaveReferralRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.svc.SaveReferral(c.Request.Context(), authrest.CurrentUser(c).ID, req.Source, req.Detail); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}
