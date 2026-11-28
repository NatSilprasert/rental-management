package rest

import "rental-management/backend/internal/modules/onboarding/entity"

type SaveReferralRequest struct {
	Source entity.Source `json:"source" binding:"required,oneof=friend facebook line search video other" enums:"friend,facebook,line,search,video,other"`
	// Detail is free text, kept only when source is "other".
	Detail string `json:"detail" binding:"max=200"`
} //	@name	SaveReferralRequest
