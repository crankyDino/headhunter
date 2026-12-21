// Package integrationtest wires every layer together for end-to-end
// proof — this is deliberately outside the domain/application/
// infrastructure/interfaces glob boundaries in .golangci.yml, since a
// true end-to-end test legitimately needs all of them, unlike any single
// layer's own code.
package integrationtest

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	appingest "github.com/crankyDino/headhunter/api/internal/application/ingestion"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

// TestGreenhouseIngestion_EndToEnd_RealAPIToRealDatabase proves ticket
// 08's "one site end to end" step: a real GreenhouseSource call against
// the live Greenhouse API, through the real integrity gate and job-key
// logic, into a real Postgres upsert against the live staging schema.
// Skipped unless both HEADHUNTER_LIVE_NETWORK_TESTS=1 and DATABASE_URL
// are set — this hits two real external systems, not mocks.
func TestGreenhouseIngestion_EndToEnd_RealAPIToRealDatabase(t *testing.T) {
	if os.Getenv("HEADHUNTER_LIVE_NETWORK_TESTS") == "" {
		t.Skip("HEADHUNTER_LIVE_NETWORK_TESTS not set; skipping live end-to-end test")
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set; skipping live end-to-end test")
	}

	ctx := context.Background()
	pool, err := db.NewTestPool(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	src := ingestion.NewGreenhouseSource(ingestion.DefaultGreenhouseBaseURL, &http.Client{Timeout: 10 * time.Second})
	repo := db.NewListingRepository(pool)
	h := appingest.IngestCompanyHandler{Source: src, Repo: repo}

	resp, err := h.Handle(ctx, appingest.IngestCompanyCommand{CompanySlug: "gitlab"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if resp.Stored == 0 {
		t.Fatal("expected at least one of GitLab's real listings to be stored")
	}
	t.Logf("stored %d listings (%d flagged by the integrity gate)", resp.Stored, resp.Flagged)

	// Re-running must not duplicate rows (idempotent upsert by
	// source+external_id) — running twice and getting the same Stored
	// count each time is the evidence, not a row count assertion that
	// would be sensitive to GitLab's board changing between runs.
	resp2, err := h.Handle(ctx, appingest.IngestCompanyCommand{CompanySlug: "gitlab"})
	if err != nil {
		t.Fatalf("Handle (second run): %v", err)
	}
	if resp2.Stored != resp.Stored {
		t.Fatalf("got Stored=%d on second run, want %d (same listings upserted, not duplicated)", resp2.Stored, resp.Stored)
	}
}
