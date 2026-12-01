package rest

import (
	"bufio"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/modules/room/port"
	workspacerest "rental-management/backend/internal/modules/workspace/adapter/rest"
	"rental-management/backend/internal/platform/apperr"
)

// AddPhoto godoc
//
//	@Summary		Add a photo to a room
//	@Description	JPEG, PNG or WebP up to 10 MB; a room holds up to 20 photos.
//	@ID				addRoomPhoto
//	@Tags			rooms
//	@Accept			multipart/form-data
//	@Produce		json
//	@Param			wid		path		string	true	"Workspace ID"
//	@Param			rid		path		string	true	"Room ID"
//	@Param			file	formData	file	true	"The image"
//	@Success		201		{object}	RoomResponse
//	@Failure		400		{object}	httpx.ErrorResponse
//	@Router			/api/workspaces/{wid}/rooms/{rid}/photos [post]
func (h *Handler) AddPhoto(c *gin.Context) {
	rid, ok := roomID(c)
	if !ok {
		return
	}
	// Room for the multipart framing around the largest allowed file.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, entity.MaxPhotoBytes+1<<20)
	header, err := c.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			_ = c.Error(apperr.Validation("The photo is larger than 10 MB"))
		} else {
			_ = c.Error(apperr.Validation("Choose a photo to upload"))
		}
		return
	}
	file, err := header.Open()
	if err != nil {
		_ = c.Error(err)
		return
	}
	defer file.Close()

	// Trust the bytes, not the file name or the browser's claimed type.
	body := bufio.NewReaderSize(file, 512)
	head, _ := body.Peek(512)
	upload := port.PhotoUpload{Body: body, Size: header.Size, ContentType: http.DetectContentType(head)}

	room, err := h.svc.AddPhoto(c.Request.Context(), workspacerest.CurrentWorkspaceID(c), rid, upload)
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
