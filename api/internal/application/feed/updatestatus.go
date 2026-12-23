package feed

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// feedStatusUpdater is the narrow slice of domain.UserFeedRepository
// this handler needs.
type feedStatusUpdater interface {
	UpdateStatus(ctx context.Context, userID, feedEntryID uuid.UUID, status domain.FeedStatus) (domain.UserFeedEntry, error)
}

type UpdateFeedStatusCommand struct {
	UserID      uuid.UUID
	FeedEntryID uuid.UUID
	Status      domain.FeedStatus
}

type UpdateFeedStatusResponse struct {
	Entry domain.UserFeedEntry
}

// UpdateFeedStatusHandler lets a user manually set a feed entry's
// status to anything, at any time (spec Round 2 amendment — the
// tracker reflects reality, it doesn't enforce a workflow on the
// user). Ownership is enforced entirely by the repository's userID
// scoping (ADR-0003/AGENTS.md rule 3).
type UpdateFeedStatusHandler struct {
	Feed feedStatusUpdater
}

func (h UpdateFeedStatusHandler) Handle(ctx context.Context, cmd UpdateFeedStatusCommand) (UpdateFeedStatusResponse, error) {
	entry, err := h.Feed.UpdateStatus(ctx, cmd.UserID, cmd.FeedEntryID, cmd.Status)
	if err != nil {
		return UpdateFeedStatusResponse{}, err
	}
	return UpdateFeedStatusResponse{Entry: entry}, nil
}
