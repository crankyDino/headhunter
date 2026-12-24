// Command worker is a second composition root alongside cmd/server (see
// ADR-0002): it claims pending jobs from the queue (scoring/tailoring —
// see domain/job.go) and runs the actual LLM-backed call, so the HTTP
// request that enqueued the job never blocks on it.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/agent"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/config"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

// pollInterval is how often the worker checks for a pending job when
// the queue was last found empty. Short enough that a user isn't kept
// waiting noticeably longer than the LLM call itself would take.
const pollInterval = 500 * time.Millisecond

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.DatabaseURL == "" {
		log.Fatalf("config: DATABASE_URL is required")
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	jobRepo := db.NewJobRepository(pool)
	cvRepo := db.NewCVRepository(pool)
	listingRepo := db.NewListingRepository(pool)
	alignmentScorer := agent.NewHermesAgentClient(cfg.HermesAPIURL, cfg.HermesAPIKey)

	w := worker{
		Jobs:     jobRepo,
		CVs:      cvRepo,
		Listings: listingRepo,
		Scorer:   alignmentScorer,
		Tailor:   alignmentScorer,
	}

	log.Printf("headhunter worker started, polling every %s", pollInterval)
	for {
		processed, err := w.processOne(ctx)
		if err != nil {
			log.Printf("worker: %v", err)
		}
		if !processed {
			time.Sleep(pollInterval)
		}
	}
}

// worker builds its own domain.CV/domain.Listing fetches directly
// rather than going through the mediator, since it isn't serving HTTP
// requests (see ADR-0002: cmd/worker is its own composition root, not
// required to route through the same mediator instance as cmd/server).
type worker struct {
	Jobs     domain.JobRepository
	CVs      domain.CVRepository
	Listings domain.ListingRepository
	Scorer   domain.AlignmentScorer
	Tailor   domain.CVTailor
}

// processOne claims and runs at most one job. Returns processed=false
// (not an error) when the queue was empty, so the caller knows to
// sleep before polling again instead of busy-looping.
func (w worker) processOne(ctx context.Context) (processed bool, err error) {
	job, err := w.Jobs.ClaimNext(ctx)
	if err != nil {
		if errors.Is(err, domain.ErrNoPendingJob) {
			return false, nil
		}
		return false, err
	}

	result, runErr := w.run(ctx, job)
	if runErr != nil {
		if failErr := w.Jobs.Fail(ctx, job.ID, runErr.Error()); failErr != nil {
			return true, failErr
		}
		return true, nil
	}
	if err := w.Jobs.Complete(ctx, job.ID, result); err != nil {
		return true, err
	}
	return true, nil
}

func (w worker) run(ctx context.Context, job domain.Job) ([]byte, error) {
	switch job.Type {
	case domain.JobTypeScore:
		var payload appjobs.ScorePayload
		if err := payload.Decode(job.Payload); err != nil {
			return nil, err
		}
		cv, err := w.CVs.Get(ctx, job.UserID, payload.CVID)
		if err != nil {
			return nil, err
		}
		listing, err := w.Listings.Get(ctx, payload.ListingID)
		if err != nil {
			return nil, err
		}
		score, err := w.Scorer.ScoreAlignment(ctx, cv, listing)
		if err != nil {
			return nil, err
		}
		return json.Marshal(score)

	case domain.JobTypeTailor:
		var payload appjobs.TailorPayload
		if err := payload.Decode(job.Payload); err != nil {
			return nil, err
		}
		cv, err := w.CVs.Get(ctx, job.UserID, payload.CVID)
		if err != nil {
			return nil, err
		}
		listing, err := w.Listings.Get(ctx, payload.ListingID)
		if err != nil {
			return nil, err
		}
		tailored, err := w.Tailor.TailorCV(ctx, cv, listing)
		if err != nil {
			return nil, err
		}
		return json.Marshal(tailored)

	default:
		return nil, errors.New("worker: unknown job type: " + string(job.Type))
	}
}
