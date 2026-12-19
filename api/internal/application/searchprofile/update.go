package searchprofile

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type UpdateCommand struct {
	UserID  uuid.UUID
	ID      uuid.UUID
	Profile domain.SearchProfile
}

type UpdateResponse struct {
	Profile domain.SearchProfile
}

type UpdateHandler struct {
	Repo domain.SearchProfileRepository
}

func (h UpdateHandler) Handle(ctx context.Context, cmd UpdateCommand) (UpdateResponse, error) {
	updated, err := h.Repo.Update(ctx, cmd.UserID, cmd.ID, cmd.Profile)
	if err != nil {
		return UpdateResponse{}, err
	}
	return UpdateResponse{Profile: updated}, nil
}
