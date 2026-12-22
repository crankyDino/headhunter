package feed

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// profileOwnershipChecker and feedReader are the narrow slices this
// handler needs, same pattern as populatefeeds.go's interfaces.
type profileOwnershipChecker interface {
	Get(ctx context.Context, userID, id uuid.UUID) (domain.SearchProfile, error)
}

type feedReader interface {
	ListForProfile(ctx context.Context, userID, searchProfileID uuid.UUID) ([]domain.FeedItem, error)
}

type GetFeedQuery struct {
	UserID          uuid.UUID
	SearchProfileID uuid.UUID
}

type GetFeedResponse struct {
	Items []domain.FeedItem
}

// GetFeedHandler serves a user's feed for one of their own search
// profiles. It checks ownership via Profiles.Get before ever touching
// the feed — a profile that isn't the caller's returns
// domain.ErrSearchProfileNotFound, the same error as any other "not
// found vs. not yours" case (see AGENTS.md rule 3).
type GetFeedHandler struct {
	Profiles profileOwnershipChecker
	Feed     feedReader
}

func (h GetFeedHandler) Handle(ctx context.Context, q GetFeedQuery) (GetFeedResponse, error) {
	if _, err := h.Profiles.Get(ctx, q.UserID, q.SearchProfileID); err != nil {
		return GetFeedResponse{}, err
	}
	items, err := h.Feed.ListForProfile(ctx, q.UserID, q.SearchProfileID)
	if err != nil {
		return GetFeedResponse{}, err
	}
	return GetFeedResponse{Items: items}, nil
}
