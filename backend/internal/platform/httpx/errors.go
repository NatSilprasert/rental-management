package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"rental-management/backend/internal/platform/apperr"
)

// ErrorResponse is the JSON body of every non-2xx response.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
} //	@name	ErrorResponse

type ErrorBody struct {
	Code      string       `json:"code" example:"not_found"`
	Message   string       `json:"message" example:"Room not found"`
	Fields    []FieldError `json:"fields,omitempty"`
	RequestID string       `json:"requestId,omitempty"`
} //	@name	ErrorBody

type FieldError struct {
	Field string `json:"field" example:"name"`
	Rule  string `json:"rule" example:"required"`
} //	@name	FieldError

var statusByKind = map[apperr.Kind]int{
	apperr.KindNotFound:     http.StatusNotFound,
	apperr.KindConflict:     http.StatusConflict,
	apperr.KindValidation:   http.StatusBadRequest,
	apperr.KindUnauthorized: http.StatusUnauthorized,
	apperr.KindForbidden:    http.StatusForbidden,
	apperr.KindInternal:     http.StatusInternalServerError,
}

// ErrorHandler is the only place errors become HTTP responses.
// Handlers just do `_ = c.Error(err); return`.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		err := c.Errors.Last().Err
		status, body := toResponse(err)
		body.RequestID = RequestIDFrom(c)

		if status >= 500 {
			slog.ErrorContext(c.Request.Context(), "request failed",
				"error", err, "path", c.FullPath(), "request_id", body.RequestID)
		}
		c.AbortWithStatusJSON(status, ErrorResponse{Error: body})
	}
}

func toResponse(err error) (int, ErrorBody) {
	// Binding/validation errors from c.ShouldBindJSON / ShouldBindQuery.
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		fields := make([]FieldError, 0, len(verrs))
		for _, fe := range verrs {
			fields = append(fields, FieldError{Field: jsonFieldPath(fe), Rule: fe.Tag()})
		}
		return http.StatusBadRequest, ErrorBody{Code: string(apperr.KindValidation), Message: "Validation failed", Fields: fields}
	}
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &syntaxErr) || errors.As(err, &typeErr) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return http.StatusBadRequest, ErrorBody{Code: string(apperr.KindValidation), Message: "Malformed request body"}
	}

	var ae *apperr.Error
	if !errors.As(err, &ae) {
		ae = apperr.Internal(err)
	}
	status, ok := statusByKind[ae.Kind]
	if !ok {
		status = http.StatusInternalServerError
	}
	return status, ErrorBody{Code: string(ae.Kind), Message: ae.Message}
}

// jsonFieldPath turns "UpdateRoomRequest.PriceMonthly" into "priceMonthly"
// (the tag name func registered in NewEngine makes Field() return JSON names).
func jsonFieldPath(fe validator.FieldError) string {
	ns := fe.Namespace()
	if i := strings.Index(ns, "."); i >= 0 {
		return ns[i+1:]
	}
	return fe.Field()
}
