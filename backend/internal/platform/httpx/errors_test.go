package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"rental-management/backend/internal/platform/apperr"
)

func TestErrorHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	type createReq struct {
		Name  string `json:"name" binding:"required"`
		Price int    `json:"priceMonthly" binding:"gte=0"`
	}

	tests := []struct {
		name       string
		handler    gin.HandlerFunc
		body       string
		wantStatus int
		wantCode   string
		wantMsg    string
		wantField  string
	}{
		{
			name:       "not found keeps safe message",
			handler:    func(c *gin.Context) { _ = c.Error(apperr.NotFound("Room not found")) },
			wantStatus: http.StatusNotFound, wantCode: "not_found", wantMsg: "Room not found",
		},
		{
			name:       "wrapped forbidden",
			handler:    func(c *gin.Context) { _ = c.Error(fmt.Errorf("svc: %w", apperr.Forbidden("No access"))) },
			wantStatus: http.StatusForbidden, wantCode: "forbidden", wantMsg: "No access",
		},
		{
			name:       "unknown error hides details",
			handler:    func(c *gin.Context) { _ = c.Error(errors.New("pq: password=secret")) },
			wantStatus: http.StatusInternalServerError, wantCode: "internal",
		},
		{
			name: "validation errors use json field names",
			handler: func(c *gin.Context) {
				var req createReq
				if err := c.ShouldBindJSON(&req); err != nil {
					_ = c.Error(err)
				}
			},
			body:       `{"priceMonthly": -1}`,
			wantStatus: http.StatusBadRequest, wantCode: "validation", wantField: "name",
		},
		{
			name: "malformed json",
			handler: func(c *gin.Context) {
				var req createReq
				if err := c.ShouldBindJSON(&req); err != nil {
					_ = c.Error(err)
				}
			},
			body:       `{"name":`,
			wantStatus: http.StatusBadRequest, wantCode: "validation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewEngine(false)
			r.POST("/x", tt.handler)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", w.Code, tt.wantStatus, w.Body)
			}
			var resp ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if resp.Error.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", resp.Error.Code, tt.wantCode)
			}
			if tt.wantMsg != "" && resp.Error.Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", resp.Error.Message, tt.wantMsg)
			}
			if strings.Contains(w.Body.String(), "secret") {
				t.Errorf("internal details leaked: %s", w.Body)
			}
			if tt.wantField != "" && (len(resp.Error.Fields) == 0 || resp.Error.Fields[0].Field != tt.wantField) {
				t.Errorf("fields = %+v, want first field %q", resp.Error.Fields, tt.wantField)
			}
			if resp.Error.RequestID == "" {
				t.Error("missing requestId")
			}
		})
	}
}

func TestAppErrIs(t *testing.T) {
	err := fmt.Errorf("repo: %w", apperr.NotFound("Room not found"))
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatal("expected errors.Is(err, ErrNotFound)")
	}
	if errors.Is(err, apperr.ErrConflict) {
		t.Fatal("NotFound must not match ErrConflict")
	}
}
