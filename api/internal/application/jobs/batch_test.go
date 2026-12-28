package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

func scoringProcessor(q *fakeQueue, scorer fakeScorer) jobs.Processor {
	return jobs.Processor{
		Jobs:     q,
		CVs:      fakeCVs{cv: domain.CV{}},
		Listings: fakeListings{listing: domain.Listing{}},
		Scorer:   scorer,
	}
}

func TestProcessBatch_DrainsQueueWhenUnderLimit(t *testing.T) {
	q := newFakeQueue(scoreJob(t), scoreJob(t))
	h := jobs.ProcessBatchHandler{Processor: scoringProcessor(q, fakeScorer{})}

	resp, err := h.Handle(context.Background(), jobs.ProcessBatchCommand{Limit: 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Claimed != 2 || resp.Succeeded != 2 || resp.Failed != 0 || len(resp.Results) != 2 {
		t.Fatalf("got %+v, want claimed=2 succeeded=2 failed=0 with 2 results", resp)
	}
}

func TestProcessBatch_RespectsLimit(t *testing.T) {
	q := newFakeQueue(scoreJob(t), scoreJob(t), scoreJob(t), scoreJob(t))
	h := jobs.ProcessBatchHandler{Processor: scoringProcessor(q, fakeScorer{})}

	resp, err := h.Handle(context.Background(), jobs.ProcessBatchCommand{Limit: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.claims != 3 {
		t.Fatalf("got %d claims, want exactly 3 (the limit)", q.claims)
	}
	if resp.Claimed != 3 || len(q.pending) != 1 {
		t.Fatalf("got claimed=%d with %d left pending, want 3 claimed and 1 left", resp.Claimed, len(q.pending))
	}
}

func TestProcessBatch_CountsFailedJobsSeparately(t *testing.T) {
	q := newFakeQueue(scoreJob(t), scoreJob(t))
	h := jobs.ProcessBatchHandler{Processor: scoringProcessor(q, fakeScorer{err: errors.New("agent: timeout")})}

	resp, err := h.Handle(context.Background(), jobs.ProcessBatchCommand{Limit: 5})
	if err != nil {
		t.Fatalf("a failed job run is not a batch error: %v", err)
	}
	if resp.Claimed != 2 || resp.Succeeded != 0 || resp.Failed != 2 {
		t.Fatalf("got %+v, want claimed=2 succeeded=0 failed=2", resp)
	}
	for _, r := range resp.Results {
		if r.Status != jobs.OutcomeFailed {
			t.Fatalf("got result status %q, want failed", r.Status)
		}
	}
}

func TestProcessBatch_StopsClaimingOnceBudgetSpent(t *testing.T) {
	q := newFakeQueue(scoreJob(t), scoreJob(t), scoreJob(t))
	now := time.Unix(0, 0)
	// Each (fake) LLM call takes 15s against a 20s budget: the first job
	// starts inside budget, the second starts at 15s (still inside), the
	// third would start at 30s — past budget, so it must never be claimed.
	scorer := fakeScorer{onCall: func() { now = now.Add(15 * time.Second) }}
	h := jobs.ProcessBatchHandler{
		Processor: scoringProcessor(q, scorer),
		Budget:    20 * time.Second,
		Now:       func() time.Time { return now },
	}

	resp, err := h.Handle(context.Background(), jobs.ProcessBatchCommand{Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.claims != 2 || resp.Claimed != 2 {
		t.Fatalf("got %d claims (resp.Claimed=%d), want 2 — no new claim once the budget is spent", q.claims, resp.Claimed)
	}
	if len(q.completed) != 2 {
		t.Fatalf("got %d completed, want both started jobs to finish and be written back", len(q.completed))
	}
}

func TestProcessBatch_CallerCancelled_FinishesInFlightJobButClaimsNoMore(t *testing.T) {
	q := newFakeQueue(scoreJob(t), scoreJob(t))
	ctx, cancel := context.WithCancel(context.Background())
	// The caller (e.g. a scheduler's HTTP client) hangs up mid-job.
	scorer := fakeScorer{onCall: cancel}
	h := jobs.ProcessBatchHandler{Processor: scoringProcessor(q, scorer)}

	resp, err := h.Handle(ctx, jobs.ProcessBatchCommand{Limit: 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.claims != 1 || resp.Claimed != 1 {
		t.Fatalf("got %d claims, want 1 — nothing new claimed after the caller went away", q.claims)
	}
	if len(q.completed) != 1 {
		t.Fatal("the in-flight job must still be written back, not left stuck in running")
	}
	for _, e := range q.writeCtxErrs {
		if e != nil {
			t.Fatalf("Complete/Fail ran on a cancelled context (%v) — the job's result would be lost", e)
		}
	}
}

func TestProcessBatch_InfraError_StopsAndReturnsPartialSummary(t *testing.T) {
	wantErr := errors.New("db: connection refused")
	q := newFakeQueue()
	q.claimErr = wantErr
	h := jobs.ProcessBatchHandler{Processor: scoringProcessor(q, fakeScorer{})}

	resp, err := h.Handle(context.Background(), jobs.ProcessBatchCommand{Limit: 5})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
	if resp.Claimed != 0 {
		t.Fatalf("got claimed=%d, want 0", resp.Claimed)
	}
}

func TestProcessBatch_NonPositiveLimit_IsRejected(t *testing.T) {
	q := newFakeQueue(scoreJob(t))
	h := jobs.ProcessBatchHandler{Processor: scoringProcessor(q, fakeScorer{})}

	_, err := h.Handle(context.Background(), jobs.ProcessBatchCommand{Limit: 0})
	if !errors.Is(err, jobs.ErrInvalidBatchLimit) {
		t.Fatalf("got err %v, want ErrInvalidBatchLimit", err)
	}
	if q.claims != 0 {
		t.Fatal("an invalid limit must not claim anything")
	}
}
