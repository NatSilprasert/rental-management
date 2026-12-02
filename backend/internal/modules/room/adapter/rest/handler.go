// Package rest is the room module's HTTP adapter.
package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/modules/room/port"
	workspacerest "rental-management/backend/internal/modules/workspace/adapter/rest"
	wsentity "rental-management/backend/internal/modules/workspace/entity"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/httpx"
)

const roomNotFound = "Room not found"

type Handler struct {
	svc port.UseCase
}

func NewHandler(svc port.UseCase) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rt httpx.Routes) {
	ws := rt.Workspace
	write := workspacerest.RequirePerm(wsentity.PermRoomWrite)

	ws.GET("/rooms", workspacerest.RequirePerm(wsentity.PermWorkspaceRead), h.List)
	ws.POST("/rooms", write, h.Create)
	ws.GET("/rooms/:rid", workspacerest.RequirePerm(wsentity.PermWorkspaceRead), h.Get)
	ws.PUT("/rooms/:rid", write, h.Update)
	ws.PUT("/rooms/:rid/status", workspacerest.RequirePerm(wsentity.PermRoomStatus), h.UpdateStatus)
	ws.DELETE("/rooms/:rid", write, h.Delete)

	ws.POST("/rooms/:rid/photos/uploads", write, h.CreatePhotoUpload)
	ws.POST("/rooms/:rid/photos", write, h.AddPhoto)
	ws.PUT("/rooms/:rid/photos/order", write, h.ReorderPhotos)
	ws.DELETE("/rooms/:rid/photos/:pid", write, h.RemovePhoto)
}

type ListRoomsQuery struct {
	PropertyName string            `form:"propertyName" binding:"max=150"`
	Status       entity.RoomStatus `form:"status" enums:"available,reserved,occupied,maintenance,unlisted"`
}

// List godoc
//
//	@Summary	List rooms
//	@ID			listRooms
//	@Tags		rooms
//	@Produce	json
//	@Param		wid		path	string			true	"Workspace ID"
//	@Param		query	query	ListRoomsQuery	false	"Filters"
//	@Success	200		{array}	RoomResponse
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/rooms [get]
func (h *Handler) List(c *gin.Context) {
	var q ListRoomsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		_ = c.Error(err)
		return
	}
	rooms, err := h.svc.ListRooms(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), port.Filter{PropertyName: q.PropertyName, Status: q.Status})
	if err != nil {
		_ = c.Error(err)
		return
	}
	out := make([]RoomResponse, len(rooms))
	for i := range rooms {
		out[i] = toRoomResponse(&rooms[i])
	}
	c.JSON(http.StatusOK, out)
}

// Create godoc
//
//	@Summary	Add a room
//	@ID			createRoom
//	@Tags		rooms
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string		true	"Workspace ID"
//	@Param		body	body		RoomRequest	true	"Room"
//	@Success	201		{object}	RoomResponse
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Failure	409		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/rooms [post]
func (h *Handler) Create(c *gin.Context) {
	var req RoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	r, err := h.svc.CreateRoom(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), req.details())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toRoomResponse(r))
}

// Get godoc
//
//	@Summary	Get a room
//	@ID			getRoom
//	@Tags		rooms
//	@Produce	json
//	@Param		wid	path		string	true	"Workspace ID"
//	@Param		rid	path		string	true	"Room ID"
//	@Success	200	{object}	RoomResponse
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/rooms/{rid} [get]
func (h *Handler) Get(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	r, err := h.svc.GetRoom(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toRoomResponse(r))
}

// Update godoc
//
//	@Summary	Replace a room's details
//	@ID			updateRoom
//	@Tags		rooms
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string		true	"Workspace ID"
//	@Param		rid		path		string		true	"Room ID"
//	@Param		body	body		RoomRequest	true	"Every field"
//	@Success	200		{object}	RoomResponse
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Failure	409		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/rooms/{rid} [put]
func (h *Handler) Update(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	var req RoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	r, err := h.svc.UpdateRoom(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid, req.details())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toRoomResponse(r))
}

// UpdateStatus godoc
//
//	@Summary		Change a room's status
//	@Description	Staff may do this even though they can't edit the rest of the room.
//	@ID				updateRoomStatus
//	@Tags			rooms
//	@Accept			json
//	@Produce		json
//	@Param			wid		path		string				true	"Workspace ID"
//	@Param			rid		path		string				true	"Room ID"
//	@Param			body	body		RoomStatusRequest	true	"New status"
//	@Success		200		{object}	RoomResponse
//	@Failure		400		{object}	httpx.ErrorResponse
//	@Router			/api/workspaces/{wid}/rooms/{rid}/status [put]
func (h *Handler) UpdateStatus(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	var req RoomStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	r, err := h.svc.ChangeRoomStatus(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid, req.Status, parseDate(req.AvailableFrom))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toRoomResponse(r))
}

// Delete godoc
//
//	@Summary	Delete a room
//	@ID			deleteRoom
//	@Tags		rooms
//	@Param		wid	path	string	true	"Workspace ID"
//	@Param		rid	path	string	true	"Room ID"
//	@Success	204
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/rooms/{rid} [delete]
func (h *Handler) Delete(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteRoom(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func roomID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("rid"))
	if err != nil {
		_ = c.Error(apperr.NotFound(roomNotFound))
		return uuid.Nil, false
	}
	return id, true
}
