// Package entity holds the onboarding module's domain types.
package entity

import "github.com/google/uuid"

// Source is how a user says they heard about the product.
type Source string //	@name	ReferralSource

const (
	SourceFriend   Source = "friend"
	SourceFacebook Source = "facebook"
	SourceLINE     Source = "line"
	SourceSearch   Source = "search"
	SourceVideo    Source = "video"
	SourceOther    Source = "other"
)

// MaxDetailLength is counted in characters, so Thai text isn't penalised.
const MaxDetailLength = 200

func (s Source) Valid() bool {
	switch s {
	case SourceFriend, SourceFacebook, SourceLINE, SourceSearch, SourceVideo, SourceOther:
		return true
	}
	return false
}

// Referral is one user's answer. Detail is free text for SourceOther only.
type Referral struct {
	UserID uuid.UUID
	Source Source
	Detail string
}
