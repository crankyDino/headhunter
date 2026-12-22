package scoring_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/scoring"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeCVGetter struct {
	cvs map[uuid.UUID]domain.CV
}

func (f fakeCVGetter) Get(_ context.Context, userID, id uuid.UUID) (domain.CV, error) {
	cv, ok := f.cvs[id]
	if !ok {
		return domain.CV{}, domain.ErrCVNotFound
	}
	_ = userID // ownership check already proven at the repository layer; the fake trusts the id map
	return cv, nil
}

type fakeListingGetter struct {
	listings map[uuid.UUID]domain.Listing
}

func (f fakeListingGetter) Get(_ context.Context, id uuid.UUID) (domain.Listing, error) {
	l, ok := f.listings[id]
	if !ok {
		return domain.Listing{}, domain.ErrListingNotFound
	}
	return l, nil
}

type fakeScorer struct {
	score domain.AlignmentScore
	err   error
	// gotCV/gotListing capture what was actually passed, to prove the
	// handler wires the right CV/listing through, not just any value.
	gotCV      domain.CV
	gotListing domain.Listing
}

func (f *fakeScorer) ScoreAlignment(_ context.Context, cv domain.CV, listing domain.Listing) (domain.AlignmentScore, error) {
	f.gotCV = cv
	f.gotListing = listing
	return f.score, f.err
}

func TestScoreListingHandler_FetchesCVAndListingThenScores(t *testing.T) {
	userID := uuid.New()
	cvID := uuid.New()
	listingID := uuid.New()
	cv := domain.CV{ID: cvID, Label: "Master"}
	listing := domain.Listing{ID: listingID, Title: "Go Engineer"}
	scorer := &fakeScorer{score: domain.AlignmentScore{FitScore: 77}}

	h := scoring.ScoreListingHandler{
		CVs:      fakeCVGetter{cvs: map[uuid.UUID]domain.CV{cvID: cv}},
		Listings: fakeListingGetter{listings: map[uuid.UUID]domain.Listing{listingID: listing}},
		Scorer:   scorer,
	}

	resp, err := h.Handle(context.Background(), scoring.ScoreListingQuery{UserID: userID, CVID: cvID, ListingID: listingID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Score.FitScore != 77 {
		t.Fatalf("got FitScore %d, want 77", resp.Score.FitScore)
	}
	if scorer.gotCV.ID != cvID || scorer.gotListing.ID != listingID {
		t.Fatalf("scorer received the wrong CV/listing: %+v / %+v", scorer.gotCV, scorer.gotListing)
	}
}

func TestScoreListingHandler_CVNotOwnedByCaller_PropagatesNotFound(t *testing.T) {
	h := scoring.ScoreListingHandler{
		CVs:      fakeCVGetter{cvs: map[uuid.UUID]domain.CV{}},
		Listings: fakeListingGetter{listings: map[uuid.UUID]domain.Listing{}},
		Scorer:   &fakeScorer{},
	}

	_, err := h.Handle(context.Background(), scoring.ScoreListingQuery{UserID: uuid.New(), CVID: uuid.New(), ListingID: uuid.New()})
	if err != domain.ErrCVNotFound {
		t.Fatalf("got %v, want ErrCVNotFound", err)
	}
}

func TestScoreListingHandler_ListingNotFound_PropagatesError(t *testing.T) {
	cvID := uuid.New()
	h := scoring.ScoreListingHandler{
		CVs:      fakeCVGetter{cvs: map[uuid.UUID]domain.CV{cvID: {ID: cvID}}},
		Listings: fakeListingGetter{listings: map[uuid.UUID]domain.Listing{}},
		Scorer:   &fakeScorer{},
	}

	_, err := h.Handle(context.Background(), scoring.ScoreListingQuery{UserID: uuid.New(), CVID: cvID, ListingID: uuid.New()})
	if err != domain.ErrListingNotFound {
		t.Fatalf("got %v, want ErrListingNotFound", err)
	}
}
