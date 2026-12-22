// Command server is the composition root: it is the only place that wires
// concrete infrastructure into application handlers and builds the HTTP
// router. No other package constructs the mediator or registers handlers.
package main

import (
	"context"
	"log"
	"net/http"

	appaccount "github.com/crankyDino/headhunter/api/internal/application/account"
	appcv "github.com/crankyDino/headhunter/api/internal/application/cv"
	appfeed "github.com/crankyDino/headhunter/api/internal/application/feed"
	"github.com/crankyDino/headhunter/api/internal/application/ping"
	appsp "github.com/crankyDino/headhunter/api/internal/application/searchprofile"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/auth"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/config"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.DatabaseURL == "" {
		log.Fatalf("config: DATABASE_URL is required")
	}
	if cfg.SupabaseJWTSecret == "" {
		log.Fatalf("config: SUPABASE_JWT_SECRET is required")
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	cvRepo := db.NewCVRepository(pool)
	spRepo := db.NewSearchProfileRepository(pool)
	feedRepo := db.NewUserFeedRepository(pool)
	accountRepo := db.NewAccountRepository(pool)
	settingsRepo := db.NewUserSettingsRepository(pool)
	consentRepo := db.NewConsentRepository(pool)
	verifier := auth.NewHS256Verifier(cfg.SupabaseJWTSecret)

	m := mediator.New()
	mediator.Register[ping.Query, ping.Response](m, ping.Handler{})
	mediator.Register[appcv.CreateCommand, appcv.CreateResponse](m, appcv.CreateHandler{Repo: cvRepo})
	mediator.Register[appcv.ListQuery, appcv.ListResponse](m, appcv.ListHandler{Repo: cvRepo})
	mediator.Register[appcv.GetQuery, appcv.GetResponse](m, appcv.GetHandler{Repo: cvRepo})
	mediator.Register[appsp.CreateCommand, appsp.CreateResponse](m, appsp.CreateHandler{Repo: spRepo})
	mediator.Register[appsp.ListQuery, appsp.ListResponse](m, appsp.ListHandler{Repo: spRepo})
	mediator.Register[appsp.GetQuery, appsp.GetResponse](m, appsp.GetHandler{Repo: spRepo})
	mediator.Register[appsp.UpdateCommand, appsp.UpdateResponse](m, appsp.UpdateHandler{Repo: spRepo})
	mediator.Register[appsp.DeleteCommand, appsp.DeleteResponse](m, appsp.DeleteHandler{Repo: spRepo})
	mediator.Register[appfeed.GetFeedQuery, appfeed.GetFeedResponse](m, appfeed.GetFeedHandler{Profiles: spRepo, Feed: feedRepo})
	mediator.Register[appaccount.ExportDataQuery, appaccount.ExportDataResponse](m, appaccount.ExportDataHandler{CVs: cvRepo, SearchProfiles: spRepo})
	mediator.Register[appaccount.DeleteAccountCommand, appaccount.DeleteAccountResponse](m, appaccount.DeleteAccountHandler{Repo: accountRepo})
	mediator.Register[appaccount.GetSettingsQuery, appaccount.SettingsResponse](m, appaccount.GetSettingsHandler{Repo: settingsRepo})
	mediator.Register[appaccount.UpdateSettingsCommand, appaccount.SettingsResponse](m, appaccount.UpdateSettingsHandler{Repo: settingsRepo})
	mediator.Register[appaccount.GrantConsentCommand, appaccount.ConsentResponse](m, appaccount.GrantConsentHandler{Repo: consentRepo})
	mediator.Register[appaccount.RevokeConsentCommand, appaccount.ConsentResponse](m, appaccount.RevokeConsentHandler{Repo: consentRepo})

	router := httpapi.NewRouter(m, verifier)

	addr := ":" + cfg.Port
	log.Printf("headhunter api listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server: %v", err)
	}
}
