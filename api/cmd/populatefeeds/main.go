// Command populatefeeds runs the feed-population batch job once and
// exits — a manual trigger, same "verification before automation"
// stance as cmd/ingest.
//
// Usage:
//
//	go run ./cmd/populatefeeds [-schema staging]
package main

import (
	"context"
	"flag"
	"log"

	appfeed "github.com/crankyDino/headhunter/api/internal/application/feed"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/config"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	schema := flag.String("schema", "prod", "schema to read/write: prod or staging")
	flag.Parse()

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

	h := appfeed.PopulateFeedsHandler{
		Profiles: db.NewSearchProfileRepository(pool),
		Listings: db.NewListingRepository(pool),
		Feed:     db.NewUserFeedRepository(pool),
		Settings: db.NewUserSettingsRepository(pool),
	}

	resp, err := h.Handle(ctx, appfeed.PopulateFeedsCommand{})
	if err != nil {
		log.Fatalf("populate feeds: %v", err)
	}
	log.Printf("wrote %d feed entries (schema=%s)", resp.Written, *schema)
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
