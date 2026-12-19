package cv

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// GetQuery is the mediator request for fetching one of the caller's own
// CVs by ID.
type GetQuery struct {
	UserID uuid.UUID
	ID     uuid.UUID
}

// GetResponse is the mediator response.
type GetResponse struct {
	CV domain.CV
}

// GetHandler implements mediator.Handler[GetQuery, GetResponse].
type GetHandler struct {
	Repo domain.CVRepository
}

func (h GetHandler) Handle(ctx context.Context, q GetQuery) (GetResponse, error) {
	found, err := h.Repo.Get(ctx, q.UserID, q.ID)
	if err != nil {
		return GetResponse{}, err
	}
	return GetResponse{CV: found}, nil
}
