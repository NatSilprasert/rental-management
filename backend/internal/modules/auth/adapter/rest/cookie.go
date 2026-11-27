package rest

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// cookieWriter centralises cookie attributes so they're consistent everywhere.
type cookieWriter struct {
	name   string
	secure bool
}

func (w cookieWriter) set(c *gin.Context, name, value, path string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: value, Path: path, MaxAge: maxAge,
		HttpOnly: true, Secure: w.secure, SameSite: http.SameSiteLaxMode,
	})
}

func (w cookieWriter) setSession(c *gin.Context, raw string, expiresAt time.Time) {
	w.set(c, w.name, raw, "/", int(time.Until(expiresAt).Seconds()))
}

func (w cookieWriter) clearSession(c *gin.Context) { w.set(c, w.name, "", "/", -1) }
func (w cookieWriter) setTemp(c *gin.Context, name, v string) {
	w.set(c, name, v, oauthCookiePath, oauthCookieMaxAge)
}
func (w cookieWriter) clearTemp(c *gin.Context, name string) { w.set(c, name, "", oauthCookiePath, -1) }
