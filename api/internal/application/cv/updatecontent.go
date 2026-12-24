package cv

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// UpdateContentCommand is the mediator request for editing a CV's actual
// content (summary, experience, education, skills, contact, references)
// after it's been created. Label and IsMaster are a separate concern —
// see domain.CVRepository.UpdateContent's comment.
type UpdateContentCommand struct {
	UserID uuid.UUID
	ID     uuid.UUID
	CV     domain.CV
}

type UpdateContentResponse struct {
	CV domain.CV
}

type UpdateContentHandler struct {
	Repo domain.CVRepository
}

func (h UpdateContentHandler) Handle(ctx context.Context, cmd UpdateContentCommand) (UpdateContentResponse, error) {
	updated, err := h.Repo.UpdateContent(ctx, cmd.UserID, cmd.ID, cmd.CV)
	if err != nil {
		return UpdateContentResponse{}, err
	}
	return UpdateContentResponse{CV: updated}, nil
}
