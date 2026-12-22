package domain

import "context"

// AlignmentScore is the result of scoring a CV against a listing — see
// the spec's alignment scoring feature.
type AlignmentScore struct {
	// FitScore is 0-100.
	FitScore       int
	KeywordGaps    []string
	SuggestedEdits []string
}

// AlignmentScorer is the seam for the LLM-backed scoring call — a true
// edge (an external agent call), mocked in tests rather than hit for
// real, same as every other external integration in this project.
//
// Every implementation must run the CV through StripForLLM before it
// ever reaches a prompt. This is the LLM payload firewall
// (AGENTS.md rule 4): no caller of this interface builds the LLM
// payload itself, only the implementation does, so there is exactly
// one place that can get this wrong instead of every call site.
type AlignmentScorer interface {
	ScoreAlignment(ctx context.Context, cv CV, listing Listing) (AlignmentScore, error)
}
