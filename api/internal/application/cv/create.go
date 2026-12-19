// Package cv holds the CV use cases: one mediator request + handler per
// use case, each depending only on domain.CVRepository (never the
// concrete infrastructure type — see ADR-0001).
package cv

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// CreateCommand is the mediator request for creating a CV. UserID is set
// by the HTTP layer from the authenticated request context — callers never
// take it from client input.
type CreateCommand struct {
	UserID uuid.UUID
	CV     domain.CV
}

// CreateResponse is the mediator response: the created CV, with its ID
// populated by the repository.
type CreateResponse struct {
	CV domain.CV
}

// CreateHandler implements mediator.Handler[CreateCommand, CreateResponse].
type CreateHandler struct {
	Repo domain.CVRepository
}

func (h CreateHandler) Handle(ctx context.Context, cmd CreateCommand) (CreateResponse, error) {
	created, err := h.Repo.Create(ctx, cmd.UserID, cmd.CV)
	if err != nil {
		return CreateResponse{}, err
	}
	return CreateResponse{CV: created}, nil
}
