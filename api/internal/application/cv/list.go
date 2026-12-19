package cv

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// ListQuery is the mediator request for listing the caller's own CVs.
type ListQuery struct {
	UserID uuid.UUID
}

// ListResponse is the mediator response.
type ListResponse struct {
	CVs []domain.CV
}

// ListHandler implements mediator.Handler[ListQuery, ListResponse].
type ListHandler struct {
	Repo domain.CVRepository
}

func (h ListHandler) Handle(ctx context.Context, q ListQuery) (ListResponse, error) {
	cvs, err := h.Repo.List(ctx, q.UserID)
	if err != nil {
		return ListResponse{}, err
	}
	return ListResponse{CVs: cvs}, nil
}
