// Command server is the composition root: it is the only place that wires
// concrete infrastructure into application handlers and builds the HTTP
// router. No other package constructs the mediator or registers handlers.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	appaccount "github.com/crankyDino/headhunter/api/internal/application/account"
	appcv "github.com/crankyDino/headhunter/api/internal/application/cv"
	appcvt "github.com/crankyDino/headhunter/api/internal/application/cvtemplate"
	appdigest "github.com/crankyDino/headhunter/api/internal/application/digest"
	appfeed "github.com/crankyDino/headhunter/api/internal/application/feed"
	appingest "github.com/crankyDino/headhunter/api/internal/application/ingestion"
	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/application/ping"
	apprender "github.com/crankyDino/headhunter/api/internal/application/render"
	approles "github.com/crankyDino/headhunter/api/internal/application/roles"
	appsp "github.com/crankyDino/headhunter/api/internal/application/searchprofile"
	appsourceco "github.com/crankyDino/headhunter/api/internal/application/sourcecompany"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/agent"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/auth"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/config"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
	ingestioninfra "github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
	renderinfra "github.com/crankyDino/headhunter/api/internal/infrastructure/render"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/storage"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// cvTemplatesBucket is the Supabase Storage bucket holding uploaded CV
// templates. cmd/server always talks to the prod Postgres schema (see
// db.NewPool below), so it always uses the prod bucket — the
// cv-templates-staging bucket exists for live-verification tooling
// only, matching the prod/staging Postgres schema split (buckets
// aren't schema-scoped the way Postgres tables are, so this is done
// by naming convention instead).
const cvTemplatesBucket = "cv-templates"

// sourceFactoryFunc adapts a plain function to appingest.SourceFactory,
// the same way http.HandlerFunc adapts a function to http.Handler.
type sourceFactoryFunc func(platform string) (domain.Source, error)

func (f sourceFactoryFunc) NewSource(platform string) (domain.Source, error) { return f(platform) }

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.DatabaseURL == "" {
		log.Fatalf("config: DATABASE_URL is required")
	}
	if cfg.SupabaseURL == "" && cfg.SupabaseJWTSecret == "" {
		log.Fatalf("config: SUPABASE_URL (preferred, JWKS/ES256) or SUPABASE_JWT_SECRET (legacy HS256) is required")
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
	cvTemplateRepo := db.NewCVTemplateRepository(pool)
	roleRepo := db.NewRoleRepository(pool)
	digestRepo := db.NewDigestRepository(pool)
	// Prefer JWKS/ES256 — this is Supabase's current default signing
	// scheme for new/migrated projects (this project included: its real
	// Auth-issued tokens are ES256, not HS256). HS256Verifier stays
	// available as an explicit fallback for projects still on the
	// legacy shared-secret scheme (SUPABASE_URL unset, SUPABASE_JWT_SECRET
	// set).
	var verifier domain.TokenVerifier
	if cfg.SupabaseURL != "" {
		verifier = auth.NewJWKSVerifier(cfg.SupabaseURL)
	} else {
		verifier = auth.NewHS256Verifier(cfg.SupabaseJWTSecret)
	}

	// Storage is optional at startup — SUPABASE_URL/SUPABASE_SERVICE_ROLE_KEY
	// unset just means a CV template upload will fail with a clear error
	// at the handler, not that the whole server refuses to start.
	templateStorage := storage.NewSupabaseStorageClient(cfg.SupabaseURL, cfg.SupabaseServiceRoleKey, cvTemplatesBucket)

	jobRepo := db.NewJobRepository(pool)
	listingRepo := db.NewListingRepository(pool)
	sourceCompanyRepo := db.NewSourceCompanyRepository(pool)
	ingestHTTPClient := &http.Client{Timeout: 15 * time.Second}
	// Only used by POST /internal/jobs/process (the HTTP-triggered
	// alternative to cmd/worker). HERMES_API_URL/KEY unset just means
	// those jobs get marked failed, not that the server won't start.
	alignmentScorer := agent.NewHermesAgentClient(cfg.HermesAPIURL, cfg.HermesAPIKey)

	// Same optional-at-startup treatment: no CV_RENDER_CLI_PATH/CHROMIUM_PATH
	// just means GET /cv-templates/{id}/render fails at the handler.
	documentRenderer := renderinfra.NewClient(cfg.BunPath, cfg.CVRenderCLIPath, cfg.ChromiumPath)

	// Adapts infrastructure/ingestion.NewSource (a function) to the
	// application layer's SourceFactory interface — the application
	// package never imports infrastructure directly (ADR-0001).
	sourceFactory := sourceFactoryFunc(func(platform string) (domain.Source, error) {
		return ingestioninfra.NewSource(platform, ingestHTTPClient)
	})

	m := mediator.New()
	mediator.Register[ping.Query, ping.Response](m, ping.Handler{})
	mediator.Register[appcv.CreateCommand, appcv.CreateResponse](m, appcv.CreateHandler{Repo: cvRepo})
	mediator.Register[appcv.ListQuery, appcv.ListResponse](m, appcv.ListHandler{Repo: cvRepo})
	mediator.Register[appcv.GetQuery, appcv.GetResponse](m, appcv.GetHandler{Repo: cvRepo})
	mediator.Register[appcv.UpdateContentCommand, appcv.UpdateContentResponse](m, appcv.UpdateContentHandler{Repo: cvRepo})
	mediator.Register[appsp.CreateCommand, appsp.CreateResponse](m, appsp.CreateHandler{Repo: spRepo})
	mediator.Register[appsp.ListQuery, appsp.ListResponse](m, appsp.ListHandler{Repo: spRepo})
	mediator.Register[appsp.GetQuery, appsp.GetResponse](m, appsp.GetHandler{Repo: spRepo})
	mediator.Register[appsp.UpdateCommand, appsp.UpdateResponse](m, appsp.UpdateHandler{Repo: spRepo})
	mediator.Register[appsp.DeleteCommand, appsp.DeleteResponse](m, appsp.DeleteHandler{Repo: spRepo})
	mediator.Register[appfeed.GetFeedQuery, appfeed.GetFeedResponse](m, appfeed.GetFeedHandler{Profiles: spRepo, Feed: feedRepo})
	mediator.Register[appfeed.UpdateFeedStatusCommand, appfeed.UpdateFeedStatusResponse](m, appfeed.UpdateFeedStatusHandler{Feed: feedRepo})
	mediator.Register[appaccount.ExportDataQuery, appaccount.ExportDataResponse](m, appaccount.ExportDataHandler{CVs: cvRepo, SearchProfiles: spRepo})
	mediator.Register[appaccount.DeleteAccountCommand, appaccount.DeleteAccountResponse](m, appaccount.DeleteAccountHandler{Repo: accountRepo})
	mediator.Register[appaccount.GetSettingsQuery, appaccount.SettingsResponse](m, appaccount.GetSettingsHandler{Repo: settingsRepo})
	mediator.Register[appaccount.UpdateSettingsCommand, appaccount.SettingsResponse](m, appaccount.UpdateSettingsHandler{Repo: settingsRepo})
	mediator.Register[appaccount.GrantConsentCommand, appaccount.ConsentResponse](m, appaccount.GrantConsentHandler{Repo: consentRepo})
	mediator.Register[appaccount.RevokeConsentCommand, appaccount.ConsentResponse](m, appaccount.RevokeConsentHandler{Repo: consentRepo})
	mediator.Register[appcvt.UploadCommand, appcvt.TemplateResponse](m, appcvt.UploadHandler{Storage: templateStorage, Repo: cvTemplateRepo})
	mediator.Register[appcvt.ListQuery, appcvt.ListResponse](m, appcvt.ListHandler{Repo: cvTemplateRepo})
	mediator.Register[appcvt.DeleteCommand, appcvt.DeleteResponse](m, appcvt.DeleteHandler{Repo: cvTemplateRepo, Storage: templateStorage})
	mediator.Register[appjobs.EnqueueScoreJobCommand, appjobs.EnqueueJobResponse](m, appjobs.EnqueueScoreJobHandler{Jobs: jobRepo})
	mediator.Register[appjobs.EnqueueTailorJobCommand, appjobs.EnqueueJobResponse](m, appjobs.EnqueueTailorJobHandler{Jobs: jobRepo})
	mediator.Register[appjobs.GetJobQuery, appjobs.GetJobResponse](m, appjobs.GetJobHandler{Jobs: jobRepo})
	mediator.Register[appjobs.ProcessBatchCommand, appjobs.ProcessBatchResponse](m, appjobs.ProcessBatchHandler{
		Processor: appjobs.Processor{
			Jobs:     jobRepo,
			CVs:      cvRepo,
			Listings: listingRepo,
			Scorer:   alignmentScorer,
			Tailor:   alignmentScorer,
		},
	})
	mediator.Register[approles.ListRolesQuery, approles.ListRolesResponse](m, approles.ListRolesHandler{Roles: roleRepo})
	mediator.Register[approles.SuggestRolesQuery, approles.SuggestRolesResponse](m, approles.SuggestRolesHandler{Roles: roleRepo})
	mediator.Register[appdigest.ListEligibleUsersQuery, appdigest.ListEligibleUsersResponse](m, appdigest.ListEligibleUsersHandler{Digest: digestRepo})
	mediator.Register[apprender.RenderCVQuery, apprender.RenderCVResponse](m, apprender.RenderCVHandler{Templates: cvTemplateRepo, CVs: cvRepo, Storage: templateStorage, Renderer: documentRenderer})
	mediator.Register[appingest.TriggerAllCommand, appingest.TriggerAllResponse](m, appingest.TriggerAllHandler{Companies: sourceCompanyRepo, Sources: sourceFactory, Repo: listingRepo, Roles: roleRepo})
	mediator.Register[appsourceco.ListQuery, appsourceco.ListResponse](m, appsourceco.ListHandler{Companies: sourceCompanyRepo})

	if cfg.InternalTriggerSecret == "" {
		log.Printf("HEADHUNTER_API_KEY unset: POST /internal/jobs/process is disabled")
	}
	router := httpapi.CORS(cfg.CORSAllowedOrigin)(httpapi.NewRouter(m, verifier, httpapi.WithInternalTriggerSecret(cfg.InternalTriggerSecret)))

	addr := ":" + cfg.Port
	log.Printf("headhunter api listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server: %v", err)
	}
}
