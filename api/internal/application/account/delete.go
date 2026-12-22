package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type DeleteAccountCommand struct {
	UserID uuid.UUID
}

type DeleteAccountResponse struct{}

// DeleteAccountHandler hard-deletes the caller's own account — see the
// spec's erasure right (GDPR Art. 17, POPIA s24). There is no
// cross-user case to guard against here the way other handlers do:
// UserID always comes from the caller's own authenticated token, never
// from a path/body parameter, so there is no "someone else's account"
// to accidentally delete.
type DeleteAccountHandler struct {
	Repo domain.AccountRepository
}

func (h DeleteAccountHandler) Handle(ctx context.Context, cmd DeleteAccountCommand) (DeleteAccountResponse, error) {
	if err := h.Repo.DeleteAccount(ctx, cmd.UserID); err != nil {
		return DeleteAccountResponse{}, err
	}
	return DeleteAccountResponse{}, nil
}
