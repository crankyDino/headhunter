package jobs

import (
	"context"
	"errors"
	"time"
)

// DefaultBatchBudget bounds how long one ProcessBatchCommand keeps
// *starting* new jobs. It's not a hard deadline on the request: a job
// already claimed when the budget runs out is always run to completion
// and written back, so nothing is left stuck in "running". It only stops
// new claims, so a slow LLM call can't keep an external trigger's HTTP
// request open for an unbounded number of jobs.
const DefaultBatchBudget = 20 * time.Second

// ErrInvalidBatchLimit is returned for a ProcessBatchCommand.Limit < 1.
var ErrInvalidBatchLimit = errors.New("jobs: batch limit must be at least 1")

// ProcessBatchCommand claims and runs up to Limit pending jobs in one go
// — the HTTP-triggered alternative to cmd/worker's always-on poll loop
// (see POST /internal/jobs/process).
type ProcessBatchCommand struct {
	Limit int
}

type ProcessBatchResponse struct {
	Claimed   int
	Succeeded int
	Failed    int
	Results   []Outcome
}

// ProcessBatchHandler drains the queue through the shared Processor
// until whichever comes first: the queue is empty, Limit jobs have been
// claimed, the time Budget is spent, or the caller's ctx is done.
type ProcessBatchHandler struct {
	Processor Processor
	// Budget defaults to DefaultBatchBudget when zero.
	Budget time.Duration
	// Now defaults to time.Now; overridable so tests needn't sleep.
	Now func() time.Time
}

func (h ProcessBatchHandler) Handle(ctx context.Context, cmd ProcessBatchCommand) (ProcessBatchResponse, error) {
	if cmd.Limit < 1 {
		return ProcessBatchResponse{}, ErrInvalidBatchLimit
	}
	now := h.Now
	if now == nil {
		now = time.Now
	}
	budget := h.Budget
	if budget <= 0 {
		budget = DefaultBatchBudget
	}
	deadline := now().Add(budget)

	// Once a job is claimed, it runs on a context the caller can't
	// cancel: if the trigger's HTTP client hangs up mid-job, the job
	// must still be completed/failed rather than abandoned in "running".
	// The caller's ctx is still honoured between jobs (no new claims).
	jobCtx := context.WithoutCancel(ctx)

	resp := ProcessBatchResponse{Results: []Outcome{}}
	for resp.Claimed < cmd.Limit {
		if ctx.Err() != nil || !now().Before(deadline) {
			break
		}
		outcome, processed, err := h.Processor.ProcessOne(jobCtx)
		if processed {
			resp.Claimed++
			switch outcome.Status {
			case OutcomeSucceeded:
				resp.Succeeded++
			case OutcomeFailed:
				resp.Failed++
			}
			resp.Results = append(resp.Results, outcome)
		}
		if err != nil {
			return resp, err
		}
		if !processed {
			break // queue empty
		}
	}
	return resp, nil
}
