// Package jobs holds the async-job-queue use cases for scoring and
// tailoring: enqueue a job instead of making the LLM call inline in the
// HTTP request, and look up a job's status/result. The actual
// scoring/tailoring work happens in Processor (processor.go), driven
// either by cmd/worker's poll loop or by POST /internal/jobs/process
// (ProcessBatchHandler) — never inside the enqueue/get handlers.
package jobs

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type jobEnqueuer interface {
	Enqueue(ctx context.Context, userID uuid.UUID, jobType domain.JobType, payload []byte) (domain.Job, error)
}

type jobGetter interface {
	Get(ctx context.Context, userID, id uuid.UUID) (domain.Job, error)
}

// ScorePayload and TailorPayload are the two job payload shapes — kept
// here (not in domain) since encoding/decoding them is this package's
// job alone; domain.Job only ever sees opaque bytes.
type ScorePayload struct {
	CVID      uuid.UUID `json:"cv_id"`
	ListingID uuid.UUID `json:"listing_id"`
}

func (p *ScorePayload) Decode(data []byte) error { return json.Unmarshal(data, p) }

type TailorPayload struct {
	CVID      uuid.UUID `json:"cv_id"`
	ListingID uuid.UUID `json:"listing_id"`
}

func (p *TailorPayload) Decode(data []byte) error { return json.Unmarshal(data, p) }

type EnqueueScoreJobCommand struct {
	UserID    uuid.UUID
	CVID      uuid.UUID
	ListingID uuid.UUID
}

type EnqueueJobResponse struct {
	Job domain.Job
}

type EnqueueScoreJobHandler struct {
	Jobs jobEnqueuer
}

func (h EnqueueScoreJobHandler) Handle(ctx context.Context, cmd EnqueueScoreJobCommand) (EnqueueJobResponse, error) {
	payload, err := json.Marshal(ScorePayload{CVID: cmd.CVID, ListingID: cmd.ListingID})
	if err != nil {
		return EnqueueJobResponse{}, err
	}
	job, err := h.Jobs.Enqueue(ctx, cmd.UserID, domain.JobTypeScore, payload)
	if err != nil {
		return EnqueueJobResponse{}, err
	}
	return EnqueueJobResponse{Job: job}, nil
}

type EnqueueTailorJobCommand struct {
	UserID    uuid.UUID
	CVID      uuid.UUID
	ListingID uuid.UUID
}

type EnqueueTailorJobHandler struct {
	Jobs jobEnqueuer
}

func (h EnqueueTailorJobHandler) Handle(ctx context.Context, cmd EnqueueTailorJobCommand) (EnqueueJobResponse, error) {
	payload, err := json.Marshal(TailorPayload{CVID: cmd.CVID, ListingID: cmd.ListingID})
	if err != nil {
		return EnqueueJobResponse{}, err
	}
	job, err := h.Jobs.Enqueue(ctx, cmd.UserID, domain.JobTypeTailor, payload)
	if err != nil {
		return EnqueueJobResponse{}, err
	}
	return EnqueueJobResponse{Job: job}, nil
}

type GetJobQuery struct {
	UserID uuid.UUID
	ID     uuid.UUID
}

type GetJobResponse struct {
	Job domain.Job
}

type GetJobHandler struct {
	Jobs jobGetter
}

func (h GetJobHandler) Handle(ctx context.Context, q GetJobQuery) (GetJobResponse, error) {
	job, err := h.Jobs.Get(ctx, q.UserID, q.ID)
	if err != nil {
		return GetJobResponse{}, err
	}
	return GetJobResponse{Job: job}, nil
}
