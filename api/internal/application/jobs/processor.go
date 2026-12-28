package jobs

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// OutcomeStatus is how a single claimed job ended up after ProcessOne ran
// it. It's deliberately separate from domain.JobStatus: it describes this
// one run attempt, not the job row's persisted state.
type OutcomeStatus string

const (
	OutcomeSucceeded OutcomeStatus = "succeeded"
	OutcomeFailed    OutcomeStatus = "failed"
)

// Outcome identifies one claimed job and whether running it succeeded.
// It carries no payload or result data — only what's safe to hand back
// to a caller that just triggered the work (see ProcessBatchHandler).
type Outcome struct {
	JobID  uuid.UUID
	Type   domain.JobType
	Status OutcomeStatus
}

// Processor is the shared claim-and-run logic for the job queue: claim
// the oldest pending job, run the LLM-backed scoring/tailoring call it
// describes, and write the result (or failure) back. Both cmd/worker's
// poll loop and POST /internal/jobs/process (via ProcessBatchHandler)
// run jobs through this, never through their own copy.
//
// It fetches the CV/listing directly from the repositories rather than
// going through the mediator: it's a background unit of work, not an
// HTTP use case (see ADR-0002).
type Processor struct {
	Jobs     domain.JobRepository
	CVs      domain.CVRepository
	Listings domain.ListingRepository
	Scorer   domain.AlignmentScorer
	Tailor   domain.CVTailor
}

// ProcessOne claims and runs at most one job. Returns processed=false
// (not an error) when the queue was empty, so the caller knows there's
// nothing to do right now. A job whose run fails is marked failed via
// Jobs.Fail and reported as OutcomeFailed — that's not an error either;
// err is only for infrastructure failures (claim/complete/fail itself).
func (p Processor) ProcessOne(ctx context.Context) (outcome Outcome, processed bool, err error) {
	job, err := p.Jobs.ClaimNext(ctx)
	if err != nil {
		if errors.Is(err, domain.ErrNoPendingJob) {
			return Outcome{}, false, nil
		}
		return Outcome{}, false, err
	}
	outcome = Outcome{JobID: job.ID, Type: job.Type}

	result, runErr := p.run(ctx, job)
	if runErr != nil {
		outcome.Status = OutcomeFailed
		if failErr := p.Jobs.Fail(ctx, job.ID, runErr.Error()); failErr != nil {
			return outcome, true, failErr
		}
		return outcome, true, nil
	}
	if err := p.Jobs.Complete(ctx, job.ID, result); err != nil {
		return outcome, true, err
	}
	outcome.Status = OutcomeSucceeded
	return outcome, true, nil
}

func (p Processor) run(ctx context.Context, job domain.Job) ([]byte, error) {
	switch job.Type {
	case domain.JobTypeScore:
		var payload ScorePayload
		if err := payload.Decode(job.Payload); err != nil {
			return nil, err
		}
		cv, err := p.CVs.Get(ctx, job.UserID, payload.CVID)
		if err != nil {
			return nil, err
		}
		listing, err := p.Listings.Get(ctx, payload.ListingID)
		if err != nil {
			return nil, err
		}
		score, err := p.Scorer.ScoreAlignment(ctx, cv, listing)
		if err != nil {
			return nil, err
		}
		return json.Marshal(score)

	case domain.JobTypeTailor:
		var payload TailorPayload
		if err := payload.Decode(job.Payload); err != nil {
			return nil, err
		}
		cv, err := p.CVs.Get(ctx, job.UserID, payload.CVID)
		if err != nil {
			return nil, err
		}
		listing, err := p.Listings.Get(ctx, payload.ListingID)
		if err != nil {
			return nil, err
		}
		tailored, err := p.Tailor.TailorCV(ctx, cv, listing)
		if err != nil {
			return nil, err
		}
		return json.Marshal(tailored)

	default:
		return nil, errors.New("jobs: unknown job type: " + string(job.Type))
	}
}
