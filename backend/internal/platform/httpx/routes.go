package httpx

import "github.com/gin-gonic/gin"

// Routes are the API's access levels, built once in main.go. Every handler's
// RegisterRoutes receives the same Routes and picks the group(s) it needs,
// so which guard protects a route is decided by the group, not by each handler.
type Routes struct {
	// Public: /api — no sign-in required (login, logout, webhooks).
	Public *gin.RouterGroup
	// Authed: /api — signed-in user required (auth.RequireAuth applied).
	Authed *gin.RouterGroup
	// Workspace: /api/workspaces/:wid — signed in AND a member of :wid
	// (workspace.LoadMembership applied). Add per-route permissions with
	// workspace.RequirePerm(...).
	Workspace *gin.RouterGroup
}
