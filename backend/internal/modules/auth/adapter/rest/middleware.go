package rest

import (
	"errors"

	"github.com/gin-gonic/gin"

	userentity "rental-management/backend/internal/modules/user/entity"
	"rental-management/backend/internal/platform/apperr"
)

const currentUserKey = "auth.user"

// RequireAuth rejects requests without a valid session and stores the
// signed-in user on the context (read it with CurrentUser).
func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, _ := c.Cookie(h.cookies.name)
		u, refreshedExpiry, err := h.svc.Authenticate(c.Request.Context(), raw)
		if err != nil {
			// Drop a dead cookie: while the browser holds one, the frontend
			// treats it as signed in and bounces between /login and the app.
			if raw != "" && errors.Is(err, apperr.ErrUnauthorized) {
				h.cookies.clearSession(c)
			}
			_ = c.Error(err)
			c.Abort()
			return
		}
		if refreshedExpiry != nil {
			h.cookies.setSession(c, raw, *refreshedExpiry)
		}
		c.Set(currentUserKey, u)
		c.Next()
	}
}

// CurrentUser returns the user set by RequireAuth. It panics if called on a
// route without RequireAuth, which is a programming error.
func CurrentUser(c *gin.Context) *userentity.User {
	return c.MustGet(currentUserKey).(*userentity.User)
}
