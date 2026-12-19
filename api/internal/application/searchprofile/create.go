// Package searchprofile holds the SearchProfile use cases — same shape
// as internal/application/cv.
package searchprofile

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type CreateCommand struct {
	UserID  uuid.UUID
	Profile domain.SearchProfile
}

type CreateResponse struct {
	Profile domain.SearchProfile
}

type CreateHandler struct {
	Repo domain.SearchProfileRepository
}

func (h CreateHandler) Handle(ctx context.Context, cmd CreateCommand) (CreateResponse, error) {
	created, err := h.Repo.Create(ctx, cmd.UserID, cmd.Profile)
	if err != nil {
		return CreateResponse{}, err
	}
	return CreateResponse{Profile: created}, nil
}
