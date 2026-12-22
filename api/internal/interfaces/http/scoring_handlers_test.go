package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appscoring "github.com/crankyDino/headhunter/api/internal/application/scoring"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type fakeScoringCVRepo struct {
	byID map[uuid.UUID]domain.CV
}

func (f fakeScoringCVRepo) Get(_ context.Context, _ uuid.UUID, id uuid.UUID) (domain.CV, error) {
	cv, ok := f.byID[id]
	if !ok {
		return domain.CV{}, domain.ErrCVNotFound
	}
	return cv, nil
}

type fakeScoringListingRepo struct {
	byID map[uuid.UUID]domain.Listing
}

func (f fakeScoringListingRepo) Get(_ context.Context, id uuid.UUID) (domain.Listing, error) {
	l, ok := f.byID[id]
	if !ok {
		return domain.Listing{}, domain.ErrListingNotFound
	}
	return l, nil
}

type fakeAlignmentScorer struct {
	score domain.AlignmentScore
}

func (f fakeAlignmentScorer) ScoreAlignment(context.Context, domain.CV, domain.Listing) (domain.AlignmentScore, error) {
	return f.score, nil
}

func TestScoreListing_FullFlow(t *testing.T) {
	userID := uuid.New()
	cvID := uuid.New()
	listingID := uuid.New()

	m := mediator.New()
	mediator.Register[appscoring.ScoreListingQuery, appscoring.ScoreListingResponse](m, appscoring.ScoreListingHandler{
		CVs:      fakeScoringCVRepo{byID: map[uuid.UUID]domain.CV{cvID: {ID: cvID}}},
		Listings: fakeScoringListingRepo{byID: map[uuid.UUID]domain.Listing{listingID: {ID: listingID}}},
		Scorer:   fakeAlignmentScorer{score: domain.AlignmentScore{FitScore: 91, KeywordGaps: []string{"AWS"}}},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+cvID.String()+"/listings/"+listingID.String()+"/score", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		FitScore    int      `json:"fit_score"`
		KeywordGaps []string `json:"keyword_gaps"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.FitScore != 91 || len(body.KeywordGaps) != 1 {
		t.Fatalf("got %+v", body)
	}
}

func TestScoreListing_UnknownCV_Returns404(t *testing.T) {
	userID := uuid.New()
	m := mediator.New()
	mediator.Register[appscoring.ScoreListingQuery, appscoring.ScoreListingResponse](m, appscoring.ScoreListingHandler{
		CVs:      fakeScoringCVRepo{byID: map[uuid.UUID]domain.CV{}},
		Listings: fakeScoringListingRepo{byID: map[uuid.UUID]domain.Listing{}},
		Scorer:   fakeAlignmentScorer{},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+uuid.New().String()+"/listings/"+uuid.New().String()+"/score", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestScoreListing_NoAuth_Returns401(t *testing.T) {
	m := mediator.New()
	mediator.Register[appscoring.ScoreListingQuery, appscoring.ScoreListingResponse](m, appscoring.ScoreListingHandler{
		CVs: fakeScoringCVRepo{byID: map[uuid.UUID]domain.CV{}}, Listings: fakeScoringListingRepo{byID: map[uuid.UUID]domain.Listing{}}, Scorer: fakeAlignmentScorer{},
	})
	router := httpapi.NewRouter(m, fakeVerifier{})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+uuid.New().String()+"/listings/"+uuid.New().String()+"/score", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
