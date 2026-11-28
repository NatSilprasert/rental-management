package entity

import workspaceentity "rental-management/backend/internal/modules/workspace/entity"

// MaxInvites is how many people can be invited while setting up.
const MaxInvites = 20

// Setup is everything a user filled in during onboarding. Nothing of it is
// stored until the whole flow is submitted.
type Setup struct {
	WorkspaceName string
	Invites       []Invite
	Source        Source
	SourceDetail  string
}

type Invite struct {
	Email string
	Role  workspaceentity.Role
}

// Result is what completing onboarding created.
type Result struct {
	Membership workspaceentity.Member
	Invites    []SentInvite
}

// SentInvite carries the raw token, which is only available now.
type SentInvite struct {
	Invitation workspaceentity.Invitation
	Token      string
}
