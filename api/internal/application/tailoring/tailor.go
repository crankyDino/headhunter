// Package tailoring holds the CV-tailoring use case — see the spec's
// "agent tailors a CV to a specific listing on demand" feature.
package tailoring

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

type TailorCVQuery struct {
	UserID    uuid.UUID
	CVID      uuid.UUID
	ListingID uuid.UUID
}

type TailorCVResponse struct {
	CV domain.CV
}

// TailorCVHandler fetches the caller's own CV (ownership enforced by
// cvGetter, same as scoring.ScoreListingHandler) and the shared
// listing, then tailors it. It never builds the LLM payload itself
// and never trusts the tailored result unchecked — both belong to
// domain.CVTailor's implementation alone (AGENTS.md rule 4 and the
// "never invent" validation gate).
type TailorCVHandler struct {
	CVs      cvGetter
	Listings listingGetter
	Tailor   domain.CVTailor
}

func (h TailorCVHandler) Handle(ctx context.Context, q TailorCVQuery) (TailorCVResponse, error) {
	cv, err := h.CVs.Get(ctx, q.UserID, q.CVID)
	if err != nil {
		return TailorCVResponse{}, err
	}
	listing, err := h.Listings.Get(ctx, q.ListingID)
	if err != nil {
		return TailorCVResponse{}, err
	}
	tailored, err := h.Tailor.TailorCV(ctx, cv, listing)
	if err != nil {
		return TailorCVResponse{}, err
	}
	return TailorCVResponse{CV: tailored}, nil
}
