package searchprofile

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type ListQuery struct {
	UserID uuid.UUID
}

type ListResponse struct {
	Profiles []domain.SearchProfile
}

type ListHandler struct {
	Repo domain.SearchProfileRepository
}

func (h ListHandler) Handle(ctx context.Context, q ListQuery) (ListResponse, error) {
	profiles, err := h.Repo.List(ctx, q.UserID)
	if err != nil {
		return ListResponse{}, err
	}
	return ListResponse{Profiles: profiles}, nil
}
