// Command ingest runs one ingestion pass for a single (platform,
// company) pair and exits — a manual trigger, not a scheduled job.
// Per "verification before automation" (see AGENTS.md), automatic/cron
// triggers wait until a manual run is proven reliable and useful.
//
// Usage:
//
//	go run ./cmd/ingest -platform greenhouse -company gitlab [-schema staging]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	appingest "github.com/crankyDino/headhunter/api/internal/application/ingestion"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/config"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

func main() {
	platform := flag.String("platform", "", "ATS platform: greenhouse, lever, ashby, or workable")
	company := flag.String("company", "", "company slug on that platform's job board")
	schema := flag.String("schema", "prod", "schema to write to: prod or staging")
	flag.Parse()

	if *platform == "" || *company == "" {
		fmt.Fprintln(os.Stderr, "usage: ingest -platform <greenhouse|lever|ashby|workable> -company <slug> [-schema prod|staging]")
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.DatabaseURL == "" {
		log.Fatalf("config: DATABASE_URL is required")
	}

	ctx := context.Background()

	var repo *db.ListingRepository
	switch *schema {
	case "prod":
		p, err := db.NewPool(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("db: %v", err)
		}
		defer p.Close()
		repo = db.NewListingRepository(p)
	case "staging":
		p, err := db.NewTestPool(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("db: %v", err)
		}
		defer p.Close()
		repo = db.NewListingRepository(p)
	default:
		log.Fatalf("unknown schema %q (want prod or staging)", *schema)
	}

	src, err := ingestion.NewSource(*platform, &http.Client{Timeout: 15 * time.Second})
	if err != nil {
		log.Fatalf("source: %v", err)
	}

	h := appingest.IngestCompanyHandler{Source: src, Repo: repo}
	resp, err := h.Handle(ctx, appingest.IngestCompanyCommand{CompanySlug: *company})
	if err != nil {
		log.Fatalf("ingest: %v", err)
	}

	log.Printf("stored %d listings for %s/%s (%d flagged by the integrity gate, schema=%s)",
		resp.Stored, *platform, *company, resp.Flagged, *schema)
}
