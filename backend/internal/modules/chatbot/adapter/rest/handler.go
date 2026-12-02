// Package rest is the chatbot module's HTTP adapter.
package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rental-management/backend/internal/modules/chatbot/entity"
	"rental-management/backend/internal/modules/chatbot/port"
	workspacerest "rental-management/backend/internal/modules/workspace/adapter/rest"
	wsentity "rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/httpx"
)

type Handler struct {
	svc port.UseCase
}

func NewHandler(svc port.UseCase) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rt httpx.Routes) {
	ws := rt.Workspace
	read := workspacerest.RequirePerm(wsentity.PermWorkspaceRead)
	manage := workspacerest.RequirePerm(wsentity.PermChatbotManage)

	ws.GET("/chatbot/intents", read, h.ListIntents)
	ws.POST("/chatbot/intents", manage, h.CreateIntent)
	ws.PUT("/chatbot/intents/:iid", manage, h.UpdateIntent)
	ws.DELETE("/chatbot/intents/:iid", manage, h.DeleteIntent)
	ws.GET("/chatbot/settings", read, h.GetSettings)
	ws.PUT("/chatbot/settings", manage, h.UpdateSettings)
	// Testing calls the AI, which costs money, so readers can't.
	ws.POST("/chatbot/test", manage, h.Test)
}

// ListIntents godoc
//
//	@Summary	List the chatbot's custom replies
//	@ID			listChatbotIntents
//	@Tags		chatbot
//	@Produce	json
//	@Param		wid	path	string	true	"Workspace ID"
//	@Success	200	{array}	IntentResponse
//	@Router		/api/workspaces/{wid}/chatbot/intents [get]
func (h *Handler) ListIntents(c *gin.Context) {
	intents, err := h.svc.ListIntents(c.Request.Context(), workspacerest.CurrentWorkspaceID(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toIntentResponses(intents))
}

// CreateIntent godoc
//
//	@Summary	Add a custom reply
//	@ID			createChatbotIntent
//	@Tags		chatbot
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string			true	"Workspace ID"
//	@Param		body	body		IntentRequest	true	"The custom reply"
//	@Success	201		{object}	IntentResponse
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Failure	409		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/chatbot/intents [post]
func (h *Handler) CreateIntent(c *gin.Context) {
	var req IntentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	intent, err := h.svc.CreateIntent(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), req.details())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toIntentResponse(*intent))
}

// UpdateIntent godoc
//
//	@Summary	Change a custom reply
//	@ID			updateChatbotIntent
//	@Tags		chatbot
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string			true	"Workspace ID"
//	@Param		iid		path		string			true	"Custom reply ID"
//	@Param		body	body		IntentRequest	true	"Every field"
//	@Success	200		{object}	IntentResponse
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Failure	404		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/chatbot/intents/{iid} [put]
func (h *Handler) UpdateIntent(c *gin.Context) {
	iid, ok := intentID(c)
	if !ok {
		return
	}
	var req IntentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	intent, err := h.svc.UpdateIntent(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), iid, req.details())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toIntentResponse(*intent))
}

// DeleteIntent godoc
//
//	@Summary	Delete a custom reply
//	@ID			deleteChatbotIntent
//	@Tags		chatbot
//	@Param		wid	path	string	true	"Workspace ID"
//	@Param		iid	path	string	true	"Custom reply ID"
//	@Success	204
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/chatbot/intents/{iid} [delete]
func (h *Handler) DeleteIntent(c *gin.Context) {
	iid, ok := intentID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteIntent(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), iid); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// GetSettings godoc
//
//	@Summary	Get the chatbot's settings
//	@ID			getChatbotSettings
//	@Tags		chatbot
//	@Produce	json
//	@Param		wid	path		string	true	"Workspace ID"
//	@Success	200	{object}	SettingsResponse
//	@Router		/api/workspaces/{wid}/chatbot/settings [get]
func (h *Handler) GetSettings(c *gin.Context) {
	s, err := h.svc.GetSettings(c.Request.Context(), workspacerest.CurrentWorkspaceID(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.settings(s))
}

// UpdateSettings godoc
//
//	@Summary	Change the chatbot's settings
//	@ID			updateChatbotSettings
//	@Tags		chatbot
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string			true	"Workspace ID"
//	@Param		body	body		SettingsRequest	true	"Every setting"
//	@Success	200		{object}	SettingsResponse
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/chatbot/settings [put]
func (h *Handler) UpdateSettings(c *gin.Context) {
	var req SettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	settings := req.settings()
	settings.WorkspaceID = workspacerest.CurrentWorkspaceID(c)
	s, err := h.svc.UpdateSettings(c.Request.Context(), settings)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.settings(s))
}

// Test godoc
//
//	@Summary		See how the chatbot would answer a message
//	@Description	The message is sent to the AI services. Nothing is saved.
//	@ID				testChatbotMessage
//	@Tags			chatbot
//	@Accept			json
//	@Produce		json
//	@Param			wid		path		string		true	"Workspace ID"
//	@Param			body	body		TestRequest	true	"A tenant's message"
//	@Success		200		{object}	TestResponse
//	@Failure		400		{object}	httpx.ErrorResponse
//	@Router			/api/workspaces/{wid}/chatbot/test [post]
func (h *Handler) Test(c *gin.Context) {
	var req TestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	member := workspacerest.CurrentMember(c)
	outcome, err := h.svc.Respond(c.Request.Context(), member.WorkspaceID, member.Workspace.Name, req.Message, req.turns())
	if err != nil {
		_ = c.Error(err)
		return
	}
	body, err := toTestResponse(outcome)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, body)
}

func (h *Handler) settings(s *entity.Settings) SettingsResponse {
	caps := h.svc.Capabilities()
	return SettingsResponse{SettingsFields: toSettingsFields(s), Personalities: toPersonalities(), AIProvider: caps.Understander, CanAnswer: caps.Answerer}
}

func intentID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("iid"))
	if err != nil {
		_ = c.Error(apperr.NotFound("Reply not found"))
		return uuid.Nil, false
	}
	return id, true
}
