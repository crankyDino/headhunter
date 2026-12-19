package searchprofile

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type GetQuery struct {
	UserID uuid.UUID
	ID     uuid.UUID
}

type GetResponse struct {
	Profile domain.SearchProfile
}

type GetHandler struct {
	Repo domain.SearchProfileRepository
}

func (h GetHandler) Handle(ctx context.Context, q GetQuery) (GetResponse, error) {
	profile, err := h.Repo.Get(ctx, q.UserID, q.ID)
	if err != nil {
		return GetResponse{}, err
	}
	return GetResponse{Profile: profile}, nil
}
