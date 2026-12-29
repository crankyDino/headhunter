package domain

import (
	"context"

	"github.com/google/uuid"
)

// DigestSummary is one user's morning-email payload (spec's Slice 11).
// Scaffold only: the counts are not computed yet (see
// application/digest.SummarizeHandler) — this type exists so the HTTP
// shape and n8n wiring can be built now, ahead of the real aggregation
// logic.
type DigestSummary struct {
	UserID         uuid.UUID
	Relevant       int
	AboveThreshold int
	ClosingSoon    int
}

// DigestRepository is the seam infrastructure implements for Slice 11.
type DigestRepository interface {
	// ListEligibleUserIDs returns every user with at least one search
	// profile who hasn't paused processing (GDPR Art.21/POPIA s71).
	ListEligibleUserIDs(ctx context.Context) ([]uuid.UUID, error)
}
