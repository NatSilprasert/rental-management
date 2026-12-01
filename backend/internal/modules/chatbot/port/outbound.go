// Package port declares the chatbot module's boundaries.
package port

import (
	"context"

	"rental-management/backend/internal/modules/chatbot/entity"
)

// Classifier picks which intent a tenant's message is about. It answers with
// one of the given intents' keys or entity.OtherIntent.
type Classifier interface {
	Classify(ctx context.Context, message string, intents []entity.Intent) (entity.Classification, error)
}
