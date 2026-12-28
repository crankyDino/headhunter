// Command worker is a second composition root alongside cmd/server (see
// ADR-0002): it claims pending jobs from the queue (scoring/tailoring —
// see domain/job.go) and runs the actual LLM-backed call, so the HTTP
// request that enqueued the job never blocks on it.
package main

import (
	"context"
	"log"
	"time"

	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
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

	// The claim-and-run logic lives in application/jobs.Processor,
	// shared with POST /internal/jobs/process (cmd/server) so the two
	// ways of draining the queue can never drift apart.
	p := appjobs.Processor{
		Jobs:     jobRepo,
		CVs:      cvRepo,
		Listings: listingRepo,
		Scorer:   alignmentScorer,
		Tailor:   alignmentScorer,
	}

	log.Printf("headhunter worker started, polling every %s", pollInterval)
	for {
		_, processed, err := p.ProcessOne(ctx)
		if err != nil {
			log.Printf("worker: %v", err)
		}
		if !processed {
			time.Sleep(pollInterval)
		}
	}
}
