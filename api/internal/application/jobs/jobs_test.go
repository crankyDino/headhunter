package jobs_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeJobRepository struct {
	enqueueFn func(ctx context.Context, userID uuid.UUID, jobType domain.JobType, payload []byte) (domain.Job, error)
	getFn     func(ctx context.Context, userID, id uuid.UUID) (domain.Job, error)
}

func (f *fakeJobRepository) Enqueue(ctx context.Context, userID uuid.UUID, jobType domain.JobType, payload []byte) (domain.Job, error) {
	return f.enqueueFn(ctx, userID, jobType, payload)
}
func (f *fakeJobRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Job, error) {
	return f.getFn(ctx, userID, id)
}
func (f *fakeJobRepository) ClaimNext(context.Context) (domain.Job, error) {
	panic("not used by this test")
}
func (f *fakeJobRepository) Complete(context.Context, uuid.UUID, []byte) error {
	panic("not used by this test")
}
func (f *fakeJobRepository) Fail(context.Context, uuid.UUID, string) error {
	panic("not used by this test")
}

func TestEnqueueScoreJobHandler_EncodesPayloadAndEnqueues(t *testing.T) {
	wantUserID := uuid.New()
	cvID := uuid.New()
	listingID := uuid.New()
	var gotUserID uuid.UUID
	var gotType domain.JobType
	var gotPayload []byte
	repo := &fakeJobRepository{
		enqueueFn: func(_ context.Context, userID uuid.UUID, jobType domain.JobType, payload []byte) (domain.Job, error) {
			gotUserID, gotType, gotPayload = userID, jobType, payload
			return domain.Job{ID: uuid.New(), UserID: userID, Type: jobType, Status: domain.JobStatusPending}, nil
		},
	}
	h := jobs.EnqueueScoreJobHandler{Jobs: repo}

	resp, err := h.Handle(context.Background(), jobs.EnqueueScoreJobCommand{UserID: wantUserID, CVID: cvID, ListingID: listingID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Job.ID == uuid.Nil {
		t.Fatal("expected a populated job ID")
	}
	if gotUserID != wantUserID || gotType != domain.JobTypeScore {
		t.Fatalf("got (%v, %v), want (%v, %v)", gotUserID, gotType, wantUserID, domain.JobTypeScore)
	}
	var payload jobs.ScorePayload
	if err := payload.Decode(gotPayload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if payload.CVID != cvID || payload.ListingID != listingID {
		t.Fatalf("got payload %+v, want CVID=%v ListingID=%v", payload, cvID, listingID)
	}
}

func TestEnqueueTailorJobHandler_EncodesPayloadAndEnqueues(t *testing.T) {
	cvID := uuid.New()
	listingID := uuid.New()
	var gotType domain.JobType
	repo := &fakeJobRepository{
		enqueueFn: func(_ context.Context, userID uuid.UUID, jobType domain.JobType, payload []byte) (domain.Job, error) {
			gotType = jobType
			return domain.Job{ID: uuid.New(), UserID: userID, Type: jobType, Status: domain.JobStatusPending}, nil
		},
	}
	h := jobs.EnqueueTailorJobHandler{Jobs: repo}

	_, err := h.Handle(context.Background(), jobs.EnqueueTailorJobCommand{UserID: uuid.New(), CVID: cvID, ListingID: listingID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotType != domain.JobTypeTailor {
		t.Fatalf("got type %v, want tailor", gotType)
	}
}

func TestGetJobHandler_ReturnsJob(t *testing.T) {
	wantUserID := uuid.New()
	jobID := uuid.New()
	repo := &fakeJobRepository{
		getFn: func(_ context.Context, userID, id uuid.UUID) (domain.Job, error) {
			if userID != wantUserID || id != jobID {
				t.Fatalf("got (%v, %v), want (%v, %v)", userID, id, wantUserID, jobID)
			}
			return domain.Job{ID: jobID, UserID: userID, Status: domain.JobStatusDone, Result: []byte(`{"fit_score":80}`)}, nil
		},
	}
	h := jobs.GetJobHandler{Jobs: repo}

	resp, err := h.Handle(context.Background(), jobs.GetJobQuery{UserID: wantUserID, ID: jobID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Job.Status != domain.JobStatusDone {
		t.Fatalf("got Status %q, want done", resp.Job.Status)
	}
}

func TestGetJobHandler_PropagatesNotFound(t *testing.T) {
	repo := &fakeJobRepository{
		getFn: func(context.Context, uuid.UUID, uuid.UUID) (domain.Job, error) {
			return domain.Job{}, domain.ErrJobNotFound
		},
	}
	h := jobs.GetJobHandler{Jobs: repo}

	_, err := h.Handle(context.Background(), jobs.GetJobQuery{UserID: uuid.New(), ID: uuid.New()})
	if err != domain.ErrJobNotFound {
		t.Fatalf("got %v, want domain.ErrJobNotFound", err)
	}
}
