package rest

type DevLoginRequest struct {
	Email string `json:"email" binding:"required,email" example:"owner@example.com"`
	Name  string `json:"name" binding:"omitempty,max=100" example:"Owner"`
} //	@name	DevLoginRequest
