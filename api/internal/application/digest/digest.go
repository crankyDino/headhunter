// Package digest holds Slice 11's (morning email) read-side use case.
// Scaffold only: ListEligibleUsersHandler is real (it lists who would
// receive a digest), but the actual per-user counts (relevant,
// above-threshold, closing-soon) aren't computed yet — see
// domain.DigestSummary's doc comment. This lets the HTTP route and
// n8n wiring exist ahead of that work, per Ashley's "build the
// scaffold, full logic can wait" call.
package digest

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type userLister interface {
	ListEligibleUserIDs(ctx context.Context) ([]uuid.UUID, error)
}

// ListEligibleUsersQuery has no fields: this is a system/internal
// query (driven by the same shared secret as POST /internal/jobs/process),
// not scoped to a single caller.
type ListEligibleUsersQuery struct{}

type ListEligibleUsersResponse struct {
	Summaries []domain.DigestSummary
}

type ListEligibleUsersHandler struct {
	Digest userLister
}

func (h ListEligibleUsersHandler) Handle(ctx context.Context, _ ListEligibleUsersQuery) (ListEligibleUsersResponse, error) {
	ids, err := h.Digest.ListEligibleUserIDs(ctx)
	if err != nil {
		return ListEligibleUsersResponse{}, err
	}
	summaries := make([]domain.DigestSummary, 0, len(ids))
	for _, id := range ids {
		// Zeroed counts: scaffold only, see package doc.
		summaries = append(summaries, domain.DigestSummary{UserID: id})
	}
	return ListEligibleUsersResponse{Summaries: summaries}, nil
}
