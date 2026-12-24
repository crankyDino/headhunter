package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeJobs struct {
	claimed      domain.Job
	claimErr     error
	completedID  uuid.UUID
	completedRes []byte
	failedID     uuid.UUID
	failedMsg    string
}

func (f *fakeJobs) Enqueue(context.Context, uuid.UUID, domain.JobType, []byte) (domain.Job, error) {
	panic("not used by this test")
}
func (f *fakeJobs) Get(context.Context, uuid.UUID, uuid.UUID) (domain.Job, error) {
	panic("not used by this test")
}
func (f *fakeJobs) ClaimNext(context.Context) (domain.Job, error) { return f.claimed, f.claimErr }
func (f *fakeJobs) Complete(_ context.Context, id uuid.UUID, result []byte) error {
	f.completedID, f.completedRes = id, result
	return nil
}
func (f *fakeJobs) Fail(_ context.Context, id uuid.UUID, msg string) error {
	f.failedID, f.failedMsg = id, msg
	return nil
}

type fakeCVs struct {
	cv  domain.CV
	err error
}

func (f fakeCVs) Create(context.Context, uuid.UUID, domain.CV) (domain.CV, error) {
	panic("not used")
}
func (f fakeCVs) Get(context.Context, uuid.UUID, uuid.UUID) (domain.CV, error) { return f.cv, f.err }
func (f fakeCVs) List(context.Context, uuid.UUID) ([]domain.CV, error)         { panic("not used") }
func (f fakeCVs) UpdateLabel(context.Context, uuid.UUID, uuid.UUID, string) (domain.CV, error) {
	panic("not used")
}
func (f fakeCVs) UpdateContent(context.Context, uuid.UUID, uuid.UUID, domain.CV) (domain.CV, error) {
	panic("not used")
}
func (f fakeCVs) Delete(context.Context, uuid.UUID, uuid.UUID) error { panic("not used") }

type fakeListings struct {
	listing domain.Listing
	err     error
}

func (f fakeListings) Get(context.Context, uuid.UUID) (domain.Listing, error) {
	return f.listing, f.err
}
func (f fakeListings) List(context.Context) ([]domain.Listing, error) { panic("not used") }
func (f fakeListings) Upsert(context.Context, domain.Listing) (domain.Listing, error) {
	panic("not used")
}

type fakeScorer struct {
	score domain.AlignmentScore
	err   error
}

func (f fakeScorer) ScoreAlignment(context.Context, domain.CV, domain.Listing) (domain.AlignmentScore, error) {
	return f.score, f.err
}

type fakeTailor struct {
	cv  domain.CV
	err error
}

func (f fakeTailor) TailorCV(context.Context, domain.CV, domain.Listing) (domain.CV, error) {
	return f.cv, f.err
}

func TestWorker_ProcessOne_EmptyQueue_ReturnsFalseNotError(t *testing.T) {
	w := worker{Jobs: &fakeJobs{claimErr: domain.ErrNoPendingJob}}

	processed, err := w.processOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if processed {
		t.Fatal("expected processed=false for an empty queue")
	}
}

func TestWorker_ProcessOne_ScoreJob_CompletesWithResult(t *testing.T) {
	cvID, listingID, userID, jobID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	payload, _ := json.Marshal(appjobs.ScorePayload{CVID: cvID, ListingID: listingID})
	jobs := &fakeJobs{claimed: domain.Job{ID: jobID, UserID: userID, Type: domain.JobTypeScore, Payload: payload}}

	w := worker{
		Jobs:     jobs,
		CVs:      fakeCVs{cv: domain.CV{ID: cvID}},
		Listings: fakeListings{listing: domain.Listing{ID: listingID}},
		Scorer:   fakeScorer{score: domain.AlignmentScore{FitScore: 88}},
	}

	processed, err := w.processOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !processed {
		t.Fatal("expected processed=true")
	}
	if jobs.completedID != jobID {
		t.Fatalf("got completedID %v, want %v", jobs.completedID, jobID)
	}
	var result domain.AlignmentScore
	if err := json.Unmarshal(jobs.completedRes, &result); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if result.FitScore != 88 {
		t.Fatalf("got FitScore %d, want 88", result.FitScore)
	}
}

func TestWorker_ProcessOne_TailorJob_CompletesWithResult(t *testing.T) {
	cvID, listingID, userID, jobID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	payload, _ := json.Marshal(appjobs.TailorPayload{CVID: cvID, ListingID: listingID})
	jobs := &fakeJobs{claimed: domain.Job{ID: jobID, UserID: userID, Type: domain.JobTypeTailor, Payload: payload}}

	w := worker{
		Jobs:     jobs,
		CVs:      fakeCVs{cv: domain.CV{ID: cvID}},
		Listings: fakeListings{listing: domain.Listing{ID: listingID}},
		Tailor:   fakeTailor{cv: domain.CV{Summary: "Tailored"}},
	}

	processed, err := w.processOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !processed {
		t.Fatal("expected processed=true")
	}
	var result domain.CV
	if err := json.Unmarshal(jobs.completedRes, &result); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if result.Summary != "Tailored" {
		t.Fatalf("got Summary %q, want %q", result.Summary, "Tailored")
	}
}

func TestWorker_ProcessOne_ScorerFails_MarksJobFailedNotError(t *testing.T) {
	cvID, listingID, jobID := uuid.New(), uuid.New(), uuid.New()
	payload, _ := json.Marshal(appjobs.ScorePayload{CVID: cvID, ListingID: listingID})
	jobs := &fakeJobs{claimed: domain.Job{ID: jobID, Type: domain.JobTypeScore, Payload: payload}}
	wantErr := errors.New("agent: non-2xx response")

	w := worker{
		Jobs:     jobs,
		CVs:      fakeCVs{cv: domain.CV{ID: cvID}},
		Listings: fakeListings{listing: domain.Listing{ID: listingID}},
		Scorer:   fakeScorer{err: wantErr},
	}

	processed, err := w.processOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error from processOne (failures go to Jobs.Fail, not up the call stack): %v", err)
	}
	if !processed {
		t.Fatal("expected processed=true even when the underlying call failed")
	}
	if jobs.failedID != jobID {
		t.Fatalf("got failedID %v, want %v", jobs.failedID, jobID)
	}
	if jobs.failedMsg != wantErr.Error() {
		t.Fatalf("got failedMsg %q, want %q", jobs.failedMsg, wantErr.Error())
	}
}
