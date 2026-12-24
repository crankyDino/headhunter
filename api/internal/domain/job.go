package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// JobType is which kind of async work a Job represents — the LLM-backed
// calls (scoring, tailoring) that used to run synchronously inside the
// HTTP request, blocking the UI on a live agent call.
type JobType string

const (
	JobTypeScore  JobType = "score"
	JobTypeTailor JobType = "tailor"
)

type JobStatus string

const (
	JobStatusPending JobStatus = "pending"
	JobStatusRunning JobStatus = "running"
	JobStatusDone    JobStatus = "done"
	JobStatusFailed  JobStatus = "failed"
)

// ScoreJobPayload and TailorJobPayload are the two payload shapes a Job
// can carry, keyed by JobType — same CVID/ListingID pair the
// synchronous endpoints always took.
type ScoreJobPayload struct {
	CVID      uuid.UUID
	ListingID uuid.UUID
}

type TailorJobPayload struct {
	CVID      uuid.UUID
	ListingID uuid.UUID
}

// Job is one row in the async job queue.
type Job struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Type   JobType
	Status JobStatus
	// Payload is the JSON-encoded ScoreJobPayload/TailorJobPayload — kept
	// as raw bytes in the domain type so JobRepository doesn't need to
	// know about every job type's shape, only Job itself does (see
	// application/jobs, which decodes it per Type).
	Payload []byte
	// Result is the JSON-encoded AlignmentScore or CV (tailored),
	// populated once Status is JobStatusDone.
	Result []byte
	Error  string
}

var (
	// ErrJobNotFound covers both "doesn't exist" and "belongs to someone
	// else" identically, same rationale as ErrCVNotFound (AGENTS.md rule 3).
	ErrJobNotFound = errors.New("domain: job not found")
	// ErrNoPendingJob is returned by JobRepository.ClaimNext when the
	// queue is empty — not an error condition for the worker, just
	// "nothing to do right now".
	ErrNoPendingJob = errors.New("domain: no pending job")
)

// JobRepository is the seam infrastructure implements for the async job
// queue.
type JobRepository interface {
	// Enqueue inserts a new pending job and returns it with its ID
	// populated.
	Enqueue(ctx context.Context, userID uuid.UUID, jobType JobType, payload []byte) (Job, error)
	// Get fetches a job by id, scoped to userID (ErrJobNotFound covers
	// both "doesn't exist" and "someone else's job").
	Get(ctx context.Context, userID, id uuid.UUID) (Job, error)
	// ClaimNext atomically claims the oldest pending job (marking it
	// running) so exactly one worker processes it — see the "for update
	// skip locked" query. Returns ErrNoPendingJob if the queue is empty.
	ClaimNext(ctx context.Context) (Job, error)
	// Complete marks a job done with its result.
	Complete(ctx context.Context, id uuid.UUID, result []byte) error
	// Fail marks a job failed with an error message.
	Fail(ctx context.Context, id uuid.UUID, errMsg string) error
}
