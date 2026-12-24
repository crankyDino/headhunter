package db_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestJobRepository_EnqueueThenClaimThenComplete(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewJobRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	enqueued, err := repo.Enqueue(ctx, userID, domain.JobTypeScore, []byte(`{"cv_id":"x"}`))
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	if enqueued.ID == uuid.Nil {
		t.Fatal("expected Enqueue to populate an ID")
	}
	if enqueued.Status != domain.JobStatusPending {
		t.Fatalf("got Status %q, want pending", enqueued.Status)
	}

	claimed, err := repo.ClaimNext(ctx)
	if err != nil {
		t.Fatalf("ClaimNext: %v", err)
	}
	if claimed.ID != enqueued.ID {
		t.Fatalf("got claimed ID %v, want %v", claimed.ID, enqueued.ID)
	}
	if claimed.Status != domain.JobStatusRunning {
		t.Fatalf("got Status %q after claim, want running", claimed.Status)
	}

	if err := repo.Complete(ctx, claimed.ID, []byte(`{"fit_score":80}`)); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	got, err := repo.Get(ctx, userID, claimed.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Status != domain.JobStatusDone {
		t.Fatalf("got Status %q, want done", got.Status)
	}
	var result struct {
		FitScore int `json:"fit_score"`
	}
	if err := json.Unmarshal(got.Result, &result); err != nil {
		t.Fatalf("decode Result: %v (raw: %s)", err, got.Result)
	}
	if result.FitScore != 80 {
		t.Fatalf("got FitScore %d, want 80", result.FitScore)
	}
}

func TestJobRepository_ClaimNext_EmptyQueue_ReturnsErrNoPendingJob(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewJobRepository(pool)
	ctx := context.Background()

	// Drain anything already pending from other tests in this run so
	// this assertion is meaningful rather than coincidentally true.
	for {
		if _, err := repo.ClaimNext(ctx); errors.Is(err, domain.ErrNoPendingJob) {
			break
		} else if err != nil {
			t.Fatalf("drain: %v", err)
		}
	}

	_, err := repo.ClaimNext(ctx)
	if !errors.Is(err, domain.ErrNoPendingJob) {
		t.Fatalf("got %v, want domain.ErrNoPendingJob", err)
	}
}

func TestJobRepository_Fail_SetsErrorAndStatus(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewJobRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	enqueued, err := repo.Enqueue(ctx, userID, domain.JobTypeTailor, []byte(`{}`))
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	if _, err := repo.ClaimNext(ctx); err != nil {
		t.Fatalf("ClaimNext: %v", err)
	}

	if err := repo.Fail(ctx, enqueued.ID, "agent timed out"); err != nil {
		t.Fatalf("Fail: %v", err)
	}

	got, err := repo.Get(ctx, userID, enqueued.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Status != domain.JobStatusFailed || got.Error != "agent timed out" {
		t.Fatalf("got %+v", got)
	}
}

func TestJobRepository_Get_WrongUser_ReturnsErrJobNotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewJobRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	enqueued, err := repo.Enqueue(ctx, userA, domain.JobTypeScore, []byte(`{}`))
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	_, err = repo.Get(ctx, userB, enqueued.ID)
	if !errors.Is(err, domain.ErrJobNotFound) {
		t.Fatalf("got %v, want domain.ErrJobNotFound", err)
	}
}
