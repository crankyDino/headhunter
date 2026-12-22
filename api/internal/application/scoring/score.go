// Package scoring holds the alignment-scoring use case — see the
// spec's "agent scores relevant listings against the user's CVs"
// feature.
package scoring

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type cvGetter interface {
	Get(ctx context.Context, userID, id uuid.UUID) (domain.CV, error)
}

type listingGetter interface {
	Get(ctx context.Context, id uuid.UUID) (domain.Listing, error)
}

type ScoreListingQuery struct {
	UserID    uuid.UUID
	CVID      uuid.UUID
	ListingID uuid.UUID
}

type ScoreListingResponse struct {
	Score domain.AlignmentScore
}

// ScoreListingHandler fetches the caller's own CV (ownership enforced
// by cvGetter — ErrCVNotFound covers both "doesn't exist" and
// "belongs to someone else", same as every other CV endpoint) and the
// shared listing, then scores them. It never builds the LLM payload
// itself — that's domain.AlignmentScorer's implementation's job alone
// (see AGENTS.md rule 4).
type ScoreListingHandler struct {
	CVs      cvGetter
	Listings listingGetter
	Scorer   domain.AlignmentScorer
}

func (h ScoreListingHandler) Handle(ctx context.Context, q ScoreListingQuery) (ScoreListingResponse, error) {
	cv, err := h.CVs.Get(ctx, q.UserID, q.CVID)
	if err != nil {
		return ScoreListingResponse{}, err
	}
	listing, err := h.Listings.Get(ctx, q.ListingID)
	if err != nil {
		return ScoreListingResponse{}, err
	}
	score, err := h.Scorer.ScoreAlignment(ctx, cv, listing)
	if err != nil {
		return ScoreListingResponse{}, err
	}
	return ScoreListingResponse{Score: score}, nil
}
