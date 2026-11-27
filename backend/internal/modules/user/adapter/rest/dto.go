// Package rest holds the user module's HTTP representations.
package rest

import (
	"time"

	"rental-management/backend/internal/modules/user/entity"
)

type UserResponse struct {
	ID        string    `json:"id" binding:"required"`
	Email     string    `json:"email" binding:"required"`
	Name      string    `json:"name" binding:"required"`
	AvatarURL string    `json:"avatarUrl" binding:"required"`
	CreatedAt time.Time `json:"createdAt" binding:"required"`
} //	@name	User

func ToUserResponse(u *entity.User) UserResponse {
	return UserResponse{ID: u.ID.String(), Email: u.Email, Name: u.Name, AvatarURL: u.AvatarURL, CreatedAt: u.CreatedAt}
}
