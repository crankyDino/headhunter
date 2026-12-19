package searchprofile

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type DeleteCommand struct {
	UserID uuid.UUID
	ID     uuid.UUID
}

type DeleteResponse struct{}

type DeleteHandler struct {
	Repo domain.SearchProfileRepository
}

func (h DeleteHandler) Handle(ctx context.Context, cmd DeleteCommand) (DeleteResponse, error) {
	if err := h.Repo.Delete(ctx, cmd.UserID, cmd.ID); err != nil {
		return DeleteResponse{}, err
	}
	return DeleteResponse{}, nil
}
