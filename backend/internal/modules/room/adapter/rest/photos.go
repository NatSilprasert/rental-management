package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	workspacerest "rental-management/backend/internal/modules/workspace/adapter/rest"
	"rental-management/backend/internal/platform/apperr"
)

// CreatePhotoUpload godoc
//
//	@Summary		Get a URL to upload a photo to
//	@Description	JPEG, PNG or WebP up to 10 MB. PUT the file to the URL, then add it with addRoomPhoto.
//	@ID				createRoomPhotoUpload
//	@Tags			rooms
//	@Accept			json
//	@Produce		json
//	@Param			wid		path		string				true	"Workspace ID"
//	@Param			rid		path		string				true	"Room ID"
//	@Param			body	body		PhotoUploadRequest	true	"The file to be uploaded"
//	@Success		201		{object}	PhotoUploadResponse
//	@Failure		400		{object}	httpx.ErrorResponse
//	@Router			/api/workspaces/{wid}/rooms/{rid}/photos/uploads [post]
func (h *Handler) CreatePhotoUpload(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	var req PhotoUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	up, err := h.svc.CreatePhotoUpload(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid, req.ContentType, req.Size)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, PhotoUploadResponse{UploadID: up.ID.String(), URL: up.URL, Headers: up.Headers})
}

// AddPhoto godoc
//
//	@Summary		Add an uploaded photo to a room
//	@Description	The file's own bytes decide whether it's accepted. A room holds up to 20 photos.
//	@ID				addRoomPhoto
//	@Tags			rooms
//	@Accept			json
//	@Produce		json
//	@Param			wid		path		string			true	"Workspace ID"
//	@Param			rid		path		string			true	"Room ID"
//	@Param			body	body		AddPhotoRequest	true	"The finished upload"
//	@Success		201		{object}	RoomResponse
//	@Failure		400		{object}	httpx.ErrorResponse
//	@Router			/api/workspaces/{wid}/rooms/{rid}/photos [post]
func (h *Handler) AddPhoto(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	var req AddPhotoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	uploadID := uuid.MustParse(req.UploadID) // checked by binding
	room, err := h.svc.AddPhoto(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid, uploadID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toRoomResponse(room))
}

// ReorderPhotos godoc
//
//	@Summary	Reorder a room's photos (the first is the cover)
//	@ID			reorderRoomPhotos
//	@Tags		rooms
//	@Accept		json
//	@Produce	json
//	@Param		wid		path		string					true	"Workspace ID"
//	@Param		rid		path		string					true	"Room ID"
//	@Param		body	body		ReorderPhotosRequest	true	"Every photo ID, in order"
//	@Success	200		{object}	RoomResponse
//	@Failure	400		{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/rooms/{rid}/photos/order [put]
func (h *Handler) ReorderPhotos(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	var req ReorderPhotosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	ids := make([]uuid.UUID, len(req.PhotoIDs))
	for i, s := range req.PhotoIDs {
		ids[i] = uuid.MustParse(s) // checked by binding
	}
	room, err := h.svc.ReorderPhotos(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid, ids)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toRoomResponse(room))
}

// RemovePhoto godoc
//
//	@Summary	Remove a photo from a room
//	@ID			removeRoomPhoto
//	@Tags		rooms
//	@Produce	json
//	@Param		wid	path		string	true	"Workspace ID"
//	@Param		rid	path		string	true	"Room ID"
//	@Param		pid	path		string	true	"Photo ID"
//	@Success	200	{object}	RoomResponse
//	@Failure	404	{object}	httpx.ErrorResponse
//	@Router		/api/workspaces/{wid}/rooms/{rid}/photos/{pid} [delete]
func (h *Handler) RemovePhoto(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	pid, err := uuid.Parse(c.Param("pid"))
	if err != nil {
		_ = c.Error(apperr.NotFound("Photo not found"))
		return
	}
	room, err := h.svc.RemovePhoto(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid, pid)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toRoomResponse(room))
}
