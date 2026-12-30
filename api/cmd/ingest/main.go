// Command ingest runs ingestion — a manual trigger, not a scheduled job.
// Per "verification before automation" (see AGENTS.md), automatic/cron
// triggers wait until a manual run is proven reliable and useful.
//
// Usage:
//
//	go run ./cmd/ingest -platform greenhouse -company gitlab [-schema staging]
//	go run ./cmd/ingest -platform greenhouse -company gitlab -add [-schema staging]
//	go run ./cmd/ingest -all [-schema staging]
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
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/config"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	platform := flag.String("platform", "", "ATS platform: greenhouse, lever, ashby, workable, adp-myjobs, or adp-workforcenow")
	company := flag.String("company", "", "company slug on that platform's job board")
	schema := flag.String("schema", "prod", "schema to write to: prod or staging")
	add := flag.Bool("add", false, "register (platform, company) in source_companies instead of ingesting it now")
	all := flag.Bool("all", false, "ingest every enabled company in source_companies, ignoring -platform/-company")
	flag.Parse()

	if !*all && (*platform == "" || *company == "") {
		fmt.Fprintln(os.Stderr, "usage: ingest -platform <p> -company <slug> [-add] [-schema prod|staging]  |  ingest -all [-schema prod|staging]")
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
	pool := mustPool(ctx, cfg.DatabaseURL, *schema)
	defer pool.Close()

	listingRepo := db.NewListingRepository(pool)
	companyRepo := db.NewSourceCompanyRepository(pool)
	roleRepo := db.NewRoleRepository(pool)
	client := &http.Client{Timeout: 15 * time.Second}

	switch {
	case *add:
		c, err := companyRepo.Add(ctx, *platform, *company)
		if err != nil {
			log.Fatalf("add: %v", err)
		}
		log.Printf("registered %s/%s (enabled=%v, schema=%s)", c.Platform, c.CompanySlug, c.Enabled, *schema)

	case *all:
		companies, err := companyRepo.ListEnabled(ctx)
		if err != nil {
			log.Fatalf("list enabled companies: %v", err)
		}
		if len(companies) == 0 {
			log.Printf("no enabled companies in source_companies (schema=%s) — register one first with -add", *schema)
			return
		}
		for _, c := range companies {
			runOne(ctx, client, listingRepo, roleRepo, c.Platform, c.CompanySlug, *schema)
		}

	default:
		runOne(ctx, client, listingRepo, roleRepo, *platform, *company, *schema)
	}
}

func runOne(ctx context.Context, client *http.Client, repo domain.ListingRepository, roles domain.RoleRepository, platform, company, schema string) {
	src, err := ingestion.NewSource(platform, client)
	if err != nil {
		log.Printf("skipping %s/%s: %v", platform, company, err)
		return
	}

	h := appingest.IngestCompanyHandler{Source: src, Repo: repo, Roles: roles}
	resp, err := h.Handle(ctx, appingest.IngestCompanyCommand{CompanySlug: company})
	if err != nil {
		log.Printf("ingest %s/%s failed: %v", platform, company, err)
		return
	}
	log.Printf("stored %d listings for %s/%s (%d flagged by the integrity gate, schema=%s)",
		resp.Stored, platform, company, resp.Flagged, schema)
}

func mustPool(ctx context.Context, databaseURL, schema string) *pgxpool.Pool {
	switch schema {
	case "prod":
		p, err := db.NewPool(ctx, databaseURL)
		if err != nil {
			log.Fatalf("db: %v", err)
		}
		return p
	case "staging":
		p, err := db.NewTestPool(ctx, databaseURL)
		if err != nil {
			log.Fatalf("db: %v", err)
		}
		return p
	default:
		log.Fatalf("unknown schema %q (want prod or staging)", schema)
		return nil
	}
}
