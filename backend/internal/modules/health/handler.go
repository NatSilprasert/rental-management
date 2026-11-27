// Package health exposes liveness/readiness checks.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) RegisterRoutes(r gin.IRouter) {
	r.GET("/healthz", h.Health)
}

type Response struct {
	Status   string `json:"status" example:"ok"`
	Database string `json:"database" example:"ok"`
} //	@name	Health

// Health godoc
//
//	@Summary	Health check
//	@ID			health
//	@Tags		health
//	@Produce	json
//	@Success	200	{object}	health.Response
//	@Failure	503	{object}	health.Response
//	@Router		/healthz [get]
func (h *Handler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	resp := Response{Status: "ok", Database: "ok"}
	sqlDB, err := h.db.DB()
	if err == nil {
		err = sqlDB.PingContext(ctx)
	}
	if err != nil {
		resp.Status, resp.Database = "degraded", "unreachable"
		c.JSON(http.StatusServiceUnavailable, resp)
		return
	}
	c.JSON(http.StatusOK, resp)
}
