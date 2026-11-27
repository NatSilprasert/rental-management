package entity

import "slices"

// Role is a member's role inside one workspace.
type Role string //	@name	Role

const (
	RoleOwner   Role = "owner"
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleStaff   Role = "staff"
	RoleViewer  Role = "viewer"
)

// rank orders roles; a member may only manage members of a strictly lower rank.
var rank = map[Role]int{RoleOwner: 5, RoleAdmin: 4, RoleManager: 3, RoleStaff: 2, RoleViewer: 1}

func (r Role) Valid() bool { _, ok := rank[r]; return ok }

// Outranks reports whether r can manage (change/remove/invite as) target.
func (r Role) Outranks(target Role) bool { return rank[r] > rank[target] }

// Permission is a single capability checked by RequirePerm.
type Permission string //	@name	Permission

const (
	PermWorkspaceRead     Permission = "workspace:read"
	PermWorkspaceUpdate   Permission = "workspace:update"
	PermWorkspaceDelete   Permission = "workspace:delete"
	PermMembersManage     Permission = "members:manage"
	PermLineConfigure     Permission = "line:configure"
	PermPropertyWrite     Permission = "property:write"
	PermRoomWrite         Permission = "room:write"
	PermRoomStatus        Permission = "room:status"
	PermChatbotManage     Permission = "chatbot:manage"
	PermConversationsRead Permission = "conversations:read"
)

// Each role lists its permissions explicitly (no inheritance magic), so the
// matrix is easy to audit. Keep in sync with the RBAC table in the plan.
var rolePermissions = map[Role][]Permission{
	RoleOwner: {
		PermWorkspaceRead, PermWorkspaceUpdate, PermWorkspaceDelete, PermMembersManage, PermLineConfigure,
		PermPropertyWrite, PermRoomWrite, PermRoomStatus, PermChatbotManage, PermConversationsRead,
	},
	RoleAdmin: {
		PermWorkspaceRead, PermWorkspaceUpdate, PermMembersManage, PermLineConfigure,
		PermPropertyWrite, PermRoomWrite, PermRoomStatus, PermChatbotManage, PermConversationsRead,
	},
	RoleManager: {
		PermWorkspaceRead, PermPropertyWrite, PermRoomWrite, PermRoomStatus, PermChatbotManage, PermConversationsRead,
	},
	RoleStaff: {
		PermWorkspaceRead, PermRoomStatus, PermConversationsRead,
	},
	RoleViewer: {
		PermWorkspaceRead, PermConversationsRead,
	},
}

func (r Role) Can(p Permission) bool { return slices.Contains(rolePermissions[r], p) }

func (r Role) Permissions() []Permission { return slices.Clone(rolePermissions[r]) }
