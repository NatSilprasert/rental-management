package rest

import (
	"rental-management/backend/internal/modules/onboarding/entity"
	workspaceentity "rental-management/backend/internal/modules/workspace/entity"
)

type CompleteOnboardingRequest struct {
	WorkspaceName string              `json:"workspaceName" binding:"required,max=100"`
	Invitations   []OnboardingInvitee `json:"invitations" binding:"max=20,dive"`
	Source        entity.Source       `json:"source" binding:"required,oneof=friend facebook line search video other" enums:"friend,facebook,line,search,video,other"`
	// SourceDetail is free text, kept only when source is "other".
	SourceDetail string `json:"sourceDetail" binding:"max=200"`
} //	@name	CompleteOnboardingRequest

type OnboardingInvitee struct {
	Email string               `json:"email" binding:"required,email,max=254"`
	Role  workspaceentity.Role `json:"role" binding:"required,oneof=admin manager staff viewer" enums:"admin,manager,staff,viewer"`
} //	@name	OnboardingInvitee

type OnboardingResultResponse struct {
	WorkspaceID string               `json:"workspaceId" binding:"required"`
	Invitations []OnboardingLinkItem `json:"invitations" binding:"required"`
} //	@name	OnboardingResult

// OnboardingLinkItem includes the shareable link; it's only returned once.
type OnboardingLinkItem struct {
	Email     string               `json:"email" binding:"required"`
	Role      workspaceentity.Role `json:"role" binding:"required" enums:"admin,manager,staff,viewer"`
	InviteURL string               `json:"inviteUrl" binding:"required"`
} //	@name	OnboardingLink
