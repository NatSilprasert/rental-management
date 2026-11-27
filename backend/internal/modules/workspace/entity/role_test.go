package entity

import "testing"

// The RBAC matrix from the plan, checked cell by cell.
func TestRolePermissions(t *testing.T) {
	all := []Role{RoleOwner, RoleAdmin, RoleManager, RoleStaff, RoleViewer}
	want := map[Permission][]Role{
		PermWorkspaceDelete:   {RoleOwner},
		PermWorkspaceUpdate:   {RoleOwner, RoleAdmin},
		PermMembersManage:     {RoleOwner, RoleAdmin},
		PermLineConfigure:     {RoleOwner, RoleAdmin},
		PermPropertyWrite:     {RoleOwner, RoleAdmin, RoleManager},
		PermRoomWrite:         {RoleOwner, RoleAdmin, RoleManager},
		PermChatbotManage:     {RoleOwner, RoleAdmin, RoleManager},
		PermRoomStatus:        {RoleOwner, RoleAdmin, RoleManager, RoleStaff},
		PermWorkspaceRead:     all,
		PermConversationsRead: all,
	}
	for perm, allowed := range want {
		for _, role := range all {
			expect := false
			for _, a := range allowed {
				if a == role {
					expect = true
				}
			}
			if got := role.Can(perm); got != expect {
				t.Errorf("%s.Can(%s) = %v, want %v", role, perm, got, expect)
			}
		}
	}
}

func TestOutranks(t *testing.T) {
	cases := []struct {
		actor, target Role
		want          bool
	}{
		{RoleOwner, RoleAdmin, true},
		{RoleAdmin, RoleAdmin, false},
		{RoleAdmin, RoleManager, true},
		{RoleManager, RoleOwner, false},
		{RoleViewer, RoleViewer, false},
	}
	for _, c := range cases {
		if got := c.actor.Outranks(c.target); got != c.want {
			t.Errorf("%s.Outranks(%s) = %v, want %v", c.actor, c.target, got, c.want)
		}
	}
}
