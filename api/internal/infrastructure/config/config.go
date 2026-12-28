// Package config loads runtime configuration from the environment.
// It is the only package allowed to read os.Getenv directly outside of
// cmd/server/main.go.
package config

import (
	"fmt"
	"os"
)

// Config holds every environment-derived setting the API needs at startup.
type Config struct {
	// Port the HTTP server listens on.
	Port string
	// DatabaseURL is the Supabase Postgres connection string (service role).
	// It is never logged.
	DatabaseURL string
	// SupabaseJWTSecret is the project's JWT shared secret, used to verify
	// bearer tokens on protected endpoints (see
	// internal/infrastructure/auth.HS256Verifier). Never logged.
	SupabaseJWTSecret string
	// SupabaseURL and SupabaseServiceRoleKey are only needed for
	// Storage-backed features (CV templates). Optional: endpoints that
	// don't touch Storage work fine without them. Never logged.
	SupabaseURL            string
	SupabaseServiceRoleKey string
	// HermesAPIURL and HermesAPIKey point at Hermes's own
	// OpenAI-compatible API server (BMO), used for CV alignment
	// scoring. Optional: endpoints that don't score work fine without
	// them. Never logged.
	HermesAPIURL string
	HermesAPIKey string
	// BunPath, CVRenderCLIPath and ChromiumPath configure the CV
	// render worker (see workers/cv-render). BunPath defaults to
	// "bun" (resolved via PATH); the other two have no default since
	// they're host-specific paths — see workers/cv-render/README.md.
	// Optional: endpoints that don't render CVs work fine without
	// them.
	BunPath         string
	CVRenderCLIPath string
	ChromiumPath    string
	// CORSAllowedOrigin is the browser origin allowed to call this API
	// (see interfaces/http.CORS). Defaults to "*" — safe here since
	// auth is Bearer-token-only (never cookies), so there's no
	// CSRF-via-credentialed-cookie risk from a permissive origin.
	CORSAllowedOrigin string
	// InternalTriggerSecret is the shared secret an external scheduler
	// must send (X-Internal-Trigger-Secret header) to call
	// POST /internal/jobs/process. No default: empty means that endpoint
	// is disabled entirely (fails closed with 404). Never logged.
	InternalTriggerSecret string
}

// Load reads configuration from the environment, applying defaults where
// the spec allows one. It does not validate DatabaseURL's presence: callers
// that need the database (anything beyond /healthz) must check for
// themselves, since the API can serve /healthz without a database.
func Load() (Config, error) {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}
	cfg := Config{
		Port:                   port,
		DatabaseURL:            os.Getenv("DATABASE_URL"),
		SupabaseJWTSecret:      os.Getenv("SUPABASE_JWT_SECRET"),
		SupabaseURL:            os.Getenv("SUPABASE_URL"),
		SupabaseServiceRoleKey: os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		HermesAPIURL:           os.Getenv("HERMES_API_URL"),
		HermesAPIKey:           os.Getenv("HERMES_API_KEY"),
		BunPath:                os.Getenv("BUN_PATH"),
		CVRenderCLIPath:        os.Getenv("CV_RENDER_CLI_PATH"),
		ChromiumPath:           os.Getenv("CHROMIUM_PATH"),
		CORSAllowedOrigin:      os.Getenv("CORS_ALLOWED_ORIGIN"),
		InternalTriggerSecret:  os.Getenv("INTERNAL_TRIGGER_SECRET"),
	}
	if cfg.BunPath == "" {
		cfg.BunPath = "bun"
	}
	if cfg.CORSAllowedOrigin == "" {
		cfg.CORSAllowedOrigin = "*"
	}
	if cfg.Port == "" {
		return Config{}, fmt.Errorf("config: API_PORT resolved empty")
	}
	return cfg, nil
}
