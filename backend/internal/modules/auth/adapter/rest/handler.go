// Package rest is the auth module's HTTP adapter: handlers, cookies and the
// RequireAuth middleware.
package rest

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"rental-management/backend/internal/config"
	"rental-management/backend/internal/modules/auth/entity"
	"rental-management/backend/internal/modules/auth/port"
	userrest "rental-management/backend/internal/modules/user/adapter/rest"
	"rental-management/backend/internal/platform/apperr"
	"rental-management/backend/internal/platform/httpx"
	"rental-management/backend/internal/platform/token"
)

const (
	oauthCookieState    = "oauth_state"
	oauthCookieNonce    = "oauth_nonce"
	oauthCookieVerifier = "oauth_verifier"
	oauthCookieRedirect = "oauth_redirect"
	oauthCookiePath     = "/api/auth/google"
	oauthCookieMaxAge   = 10 * 60
	defaultAfterLogin   = "/w"
)

type Handler struct {
	svc     port.UseCase
	cookies cookieWriter
	devMode bool
}

func NewHandler(svc port.UseCase, cfg config.Config) *Handler {
	return &Handler{
		svc:     svc,
		cookies: cookieWriter{name: cfg.Session.CookieName, secure: cfg.IsProduction()},
		devMode: cfg.DevLoginEnabled,
	}
}

func (h *Handler) RegisterRoutes(rt httpx.Routes) {
	rt.Public.GET("/auth/google/login", h.GoogleLogin)
	rt.Public.GET("/auth/google/callback", h.GoogleCallback)
	rt.Public.POST("/auth/logout", h.Logout)
	if h.devMode {
		rt.Public.POST("/auth/dev/login", h.DevLogin)
		slog.Warn("dev login is enabled: POST /api/auth/dev/login signs in any email without Google")
	}

	rt.Authed.GET("/me", h.Me)
}

// GoogleLogin godoc
//
//	@Summary		Start Google sign-in
//	@ID			googleLogin
//	@Description	Redirects to Google's consent screen. Optional `redirect` is a relative path to return to after login.
//	@Tags			auth
//	@Param			redirect	query	string	false	"Relative path to return to"
//	@Success		302
//	@Router			/api/auth/google/login [get]
func (h *Handler) GoogleLogin(c *gin.Context) {
	if !h.svc.GoogleEnabled() {
		_ = c.Error(apperr.Validation("Google sign-in is not configured on the server"))
		return
	}
	state, nonce, verifier := token.Random(24), token.Random(24), oauth2.GenerateVerifier()

	h.cookies.setTemp(c, oauthCookieState, state)
	h.cookies.setTemp(c, oauthCookieNonce, nonce)
	h.cookies.setTemp(c, oauthCookieVerifier, verifier)
	h.cookies.setTemp(c, oauthCookieRedirect, safeRedirect(c.Query("redirect")))

	c.Redirect(http.StatusFound, h.svc.GoogleAuthURL(state, nonce, verifier))
}

// GoogleCallback godoc
//
//	@Summary		Google OAuth callback
//	@ID			googleCallback
//	@Description	Google redirects here. Sets the session cookie and redirects into the app (or to /login?error=… on failure).
//	@Tags			auth
//	@Param			code	query	string	true	"Authorization code"
//	@Param			state	query	string	true	"OAuth state"
//	@Success		302
//	@Router			/api/auth/google/callback [get]
func (h *Handler) GoogleCallback(c *gin.Context) {
	state, _ := c.Cookie(oauthCookieState)
	nonce, _ := c.Cookie(oauthCookieNonce)
	verifier, _ := c.Cookie(oauthCookieVerifier)
	redirect, _ := c.Cookie(oauthCookieRedirect)
	for _, name := range []string{oauthCookieState, oauthCookieNonce, oauthCookieVerifier, oauthCookieRedirect} {
		h.cookies.clearTemp(c, name)
	}

	fail := func(reason string, err error) {
		slog.WarnContext(c.Request.Context(), "google sign-in failed", "reason", reason, "error", err)
		c.Redirect(http.StatusFound, "/login?error="+url.QueryEscape(reason))
	}

	if e := c.Query("error"); e != "" { // user cancelled, etc.
		fail("cancelled", nil)
		return
	}
	got := c.Query("state")
	if state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(got)) != 1 {
		fail("invalid_state", nil)
		return
	}

	raw, expiresAt, err := h.svc.LoginWithGoogle(c.Request.Context(), c.Query("code"), nonce, verifier, sessionMeta(c))
	if err != nil {
		reason := "signin_failed"
		if apperr.KindOf(err) == apperr.KindUnauthorized && strings.Contains(err.Error(), "not verified") {
			reason = "email_not_verified"
		}
		fail(reason, err)
		return
	}
	h.cookies.setSession(c, raw, expiresAt)
	c.Redirect(http.StatusFound, safeRedirect(redirect))
}

// DevLogin godoc
//
//	@Summary		Dev-only sign-in by email
//	@ID			devLogin
//	@Description	Only registered when DEV_LOGIN_ENABLED=true in development.
//	@Tags			auth
//	@Accept			json
//	@Param			body	body	DevLoginRequest	true	"Email to sign in as"
//	@Success		204
//	@Failure		400	{object}	httpx.ErrorResponse
//	@Router			/api/auth/dev/login [post]
func (h *Handler) DevLogin(c *gin.Context) {
	var req DevLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}
	raw, expiresAt, err := h.svc.DevLogin(c.Request.Context(), req.Email, req.Name, sessionMeta(c))
	if err != nil {
		_ = c.Error(err)
		return
	}
	h.cookies.setSession(c, raw, expiresAt)
	c.Status(http.StatusNoContent)
}

// Logout godoc
//
//	@Summary	Sign out
//	@ID			logout
//	@Tags		auth
//	@Success	204
//	@Router		/api/auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	raw, _ := c.Cookie(h.cookies.name)
	if err := h.svc.Logout(c.Request.Context(), raw); err != nil {
		_ = c.Error(err)
		return
	}
	h.cookies.clearSession(c)
	c.Status(http.StatusNoContent)
}

// Me godoc
//
//	@Summary	Current user
//	@ID			getMe
//	@Tags		auth
//	@Produce	json
//	@Success	200	{object}	userrest.UserResponse
//	@Failure	401	{object}	httpx.ErrorResponse
//	@Router		/api/me [get]
func (h *Handler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, userrest.ToUserResponse(CurrentUser(c)))
}

// safeRedirect only allows same-origin relative paths, preventing open redirects.
func safeRedirect(p string) string {
	if p == "" || !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.Contains(p, `\`) {
		return defaultAfterLogin
	}
	return p
}

func sessionMeta(c *gin.Context) entity.SessionMeta {
	return entity.SessionMeta{UserAgent: c.Request.UserAgent(), IP: c.ClientIP()}
}
