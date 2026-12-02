// Package service implements the room use cases, one per file.
package service

import (
	"errors"

	"rental-management/backend/internal/modules/room/entity"
	"rental-management/backend/internal/modules/room/port"
	"rental-management/backend/internal/platform/apperr"
)

type Service struct {
	repo   port.Repository
	photos port.PhotoStorage
	tx     port.TxManager
}

var _ port.UseCase = (*Service)(nil)

func New(repo port.Repository, photos port.PhotoStorage, tx port.TxManager) *Service {
	return &Service{repo: repo, photos: photos, tx: tx}
}

// withURLs fills in where each photo loads from.
func (s *Service) withURLs(r *entity.Room, err error) (*entity.Room, error) {
	if err != nil {
		return nil, err
	}
	for i := range r.Photos {
		r.Photos[i].URL = s.photos.URL(r.Photos[i].Key)
	}
	return r, nil
}

// explainConflict names the unique (property, building, number) rule.
func explainConflict(r *entity.Room, err error) (*entity.Room, error) {
	if errors.Is(err, apperr.ErrConflict) {
		return nil, apperr.Conflict("This property already has a room with that number")
	}
	return r, err
}
