package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

// fakeQueue is a domain.JobRepository holding a FIFO of pending jobs,
// recording every Complete/Fail call — enough to exercise both a single
// claim (ProcessOne) and a batch drain (ProcessBatchHandler).
type fakeQueue struct {
	pending   []domain.Job
	claimErr  error
	claims    int
	completed map[uuid.UUID][]byte
	failed    map[uuid.UUID]string
	// writeCtxErrs records ctx.Err() as seen by each Complete/Fail call,
	// so tests can assert per-job writes never run on a cancelled ctx.
	writeCtxErrs []error
}

func newFakeQueue(pending ...domain.Job) *fakeQueue {
	return &fakeQueue{pending: pending, completed: map[uuid.UUID][]byte{}, failed: map[uuid.UUID]string{}}
}

func (f *fakeQueue) Enqueue(context.Context, uuid.UUID, domain.JobType, []byte) (domain.Job, error) {
	panic("not used by this test")
}
func (f *fakeQueue) Get(context.Context, uuid.UUID, uuid.UUID) (domain.Job, error) {
	panic("not used by this test")
}
func (f *fakeQueue) ClaimNext(context.Context) (domain.Job, error) {
	if f.claimErr != nil {
		return domain.Job{}, f.claimErr
	}
	if len(f.pending) == 0 {
		return domain.Job{}, domain.ErrNoPendingJob
	}
	f.claims++
	j := f.pending[0]
	f.pending = f.pending[1:]
	return j, nil
}
func (f *fakeQueue) Complete(ctx context.Context, id uuid.UUID, result []byte) error {
	f.writeCtxErrs = append(f.writeCtxErrs, ctx.Err())
	f.completed[id] = result
	return nil
}
func (f *fakeQueue) Fail(ctx context.Context, id uuid.UUID, msg string) error {
	f.writeCtxErrs = append(f.writeCtxErrs, ctx.Err())
	f.failed[id] = msg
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
	// onCall, if set, runs on every ScoreAlignment call (e.g. to advance
	// a fake clock, simulating a slow LLM call).
	onCall func()
}

func (f fakeScorer) ScoreAlignment(context.Context, domain.CV, domain.Listing) (domain.AlignmentScore, error) {
	if f.onCall != nil {
		f.onCall()
	}
	return f.score, f.err
}

type fakeTailor struct {
	cv  domain.CV
	err error
}

func (f fakeTailor) TailorCV(context.Context, domain.CV, domain.Listing) (domain.CV, error) {
	return f.cv, f.err
}

func scoreJob(t *testing.T) domain.Job {
	t.Helper()
	payload, err := json.Marshal(jobs.ScorePayload{CVID: uuid.New(), ListingID: uuid.New()})
	if err != nil {
		t.Fatal(err)
	}
	return domain.Job{ID: uuid.New(), UserID: uuid.New(), Type: domain.JobTypeScore, Status: domain.JobStatusRunning, Payload: payload}
}

func TestProcessor_ProcessOne_EmptyQueue_ReturnsFalseNotError(t *testing.T) {
	p := jobs.Processor{Jobs: newFakeQueue()}

	_, processed, err := p.ProcessOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if processed {
		t.Fatal("expected processed=false for an empty queue")
	}
}

func TestProcessor_ProcessOne_ClaimError_Propagates(t *testing.T) {
	wantErr := errors.New("db: connection refused")
	q := newFakeQueue()
	q.claimErr = wantErr
	p := jobs.Processor{Jobs: q}

	_, processed, err := p.ProcessOne(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
	if processed {
		t.Fatal("expected processed=false when the claim itself failed")
	}
}

func TestProcessor_ProcessOne_ScoreJob_CompletesWithResult(t *testing.T) {
	job := scoreJob(t)
	q := newFakeQueue(job)
	p := jobs.Processor{
		Jobs:     q,
		CVs:      fakeCVs{cv: domain.CV{ID: uuid.New()}},
		Listings: fakeListings{listing: domain.Listing{ID: uuid.New()}},
		Scorer:   fakeScorer{score: domain.AlignmentScore{FitScore: 88}},
	}

	outcome, processed, err := p.ProcessOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !processed {
		t.Fatal("expected processed=true")
	}
	if outcome.JobID != job.ID || outcome.Type != domain.JobTypeScore || outcome.Status != jobs.OutcomeSucceeded {
		t.Fatalf("got outcome %+v, want {%v score succeeded}", outcome, job.ID)
	}
	var result domain.AlignmentScore
	if err := json.Unmarshal(q.completed[job.ID], &result); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if result.FitScore != 88 {
		t.Fatalf("got FitScore %d, want 88", result.FitScore)
	}
}

func TestProcessor_ProcessOne_TailorJob_CompletesWithResult(t *testing.T) {
	payload, _ := json.Marshal(jobs.TailorPayload{CVID: uuid.New(), ListingID: uuid.New()})
	job := domain.Job{ID: uuid.New(), UserID: uuid.New(), Type: domain.JobTypeTailor, Payload: payload}
	q := newFakeQueue(job)
	p := jobs.Processor{
		Jobs:     q,
		CVs:      fakeCVs{cv: domain.CV{ID: uuid.New()}},
		Listings: fakeListings{listing: domain.Listing{ID: uuid.New()}},
		Tailor:   fakeTailor{cv: domain.CV{Summary: "Tailored"}},
	}

	outcome, processed, err := p.ProcessOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !processed || outcome.Status != jobs.OutcomeSucceeded {
		t.Fatalf("got processed=%v outcome %+v, want processed succeeded", processed, outcome)
	}
	var result domain.CV
	if err := json.Unmarshal(q.completed[job.ID], &result); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if result.Summary != "Tailored" {
		t.Fatalf("got Summary %q, want %q", result.Summary, "Tailored")
	}
}

func TestProcessor_ProcessOne_ScorerFails_MarksJobFailedNotError(t *testing.T) {
	job := scoreJob(t)
	q := newFakeQueue(job)
	wantErr := errors.New("agent: non-2xx response")
	p := jobs.Processor{
		Jobs:     q,
		CVs:      fakeCVs{cv: domain.CV{ID: uuid.New()}},
		Listings: fakeListings{listing: domain.Listing{ID: uuid.New()}},
		Scorer:   fakeScorer{err: wantErr},
	}

	outcome, processed, err := p.ProcessOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error from ProcessOne (failures go to Jobs.Fail, not up the call stack): %v", err)
	}
	if !processed {
		t.Fatal("expected processed=true even when the underlying call failed")
	}
	if outcome.Status != jobs.OutcomeFailed {
		t.Fatalf("got outcome status %q, want failed", outcome.Status)
	}
	if q.failed[job.ID] != wantErr.Error() {
		t.Fatalf("got failedMsg %q, want %q", q.failed[job.ID], wantErr.Error())
	}
}

func TestProcessor_ProcessOne_UnknownJobType_MarksJobFailed(t *testing.T) {
	job := domain.Job{ID: uuid.New(), Type: domain.JobType("mystery")}
	q := newFakeQueue(job)
	p := jobs.Processor{Jobs: q}

	outcome, _, err := p.ProcessOne(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outcome.Status != jobs.OutcomeFailed {
		t.Fatalf("got outcome status %q, want failed", outcome.Status)
	}
	if _, ok := q.failed[job.ID]; !ok {
		t.Fatal("expected the unknown-type job to be marked failed")
	}
}
