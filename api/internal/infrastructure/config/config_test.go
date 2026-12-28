package config_test

import (
	"testing"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/config"
)

func TestLoad_DefaultsPortTo8080(t *testing.T) {
	t.Setenv("API_PORT", "")
	t.Setenv("DATABASE_URL", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("got port %q, want default %q", cfg.Port, "8080")
	}
}

func TestLoad_UsesExplicitPortAndDatabaseURL(t *testing.T) {
	t.Setenv("API_PORT", "9090")
	t.Setenv("DATABASE_URL", "postgresql://example")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "9090" {
		t.Fatalf("got port %q, want %q", cfg.Port, "9090")
	}
	if cfg.DatabaseURL != "postgresql://example" {
		t.Fatalf("got DatabaseURL %q, want %q", cfg.DatabaseURL, "postgresql://example")
	}
}

func TestLoad_ReadsSupabaseJWTSecret(t *testing.T) {
	t.Setenv("SUPABASE_JWT_SECRET", "shh-its-a-secret")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SupabaseJWTSecret != "shh-its-a-secret" {
		t.Fatalf("got SupabaseJWTSecret %q, want it read from the environment", cfg.SupabaseJWTSecret)
	}
}

func TestLoad_ReadsSupabaseStorageSettings(t *testing.T) {
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "shh-its-also-a-secret")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SupabaseURL != "https://example.supabase.co" {
		t.Fatalf("got SupabaseURL %q, want it read from the environment", cfg.SupabaseURL)
	}
	if cfg.SupabaseServiceRoleKey != "shh-its-also-a-secret" {
		t.Fatalf("got SupabaseServiceRoleKey %q, want it read from the environment", cfg.SupabaseServiceRoleKey)
	}
}

func TestLoad_ReadsHermesAPISettings(t *testing.T) {
	t.Setenv("HERMES_API_URL", "http://127.0.0.1:8642/v1")
	t.Setenv("HERMES_API_KEY", "shh-its-also-also-a-secret")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HermesAPIURL != "http://127.0.0.1:8642/v1" {
		t.Fatalf("got HermesAPIURL %q", cfg.HermesAPIURL)
	}
	if cfg.HermesAPIKey != "shh-its-also-also-a-secret" {
		t.Fatalf("got HermesAPIKey %q", cfg.HermesAPIKey)
	}
}

func TestLoad_BunPathDefaultsToBun(t *testing.T) {
	t.Setenv("BUN_PATH", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.BunPath != "bun" {
		t.Fatalf("got BunPath %q, want default %q", cfg.BunPath, "bun")
	}
}

func TestLoad_SupabaseStorageSettingsAreOptional(t *testing.T) {
	t.Setenv("SUPABASE_URL", "")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "")

	// Load must not fail just because Storage isn't configured — other
	// endpoints (CVs, search profiles, ...) don't need it.
	if _, err := config.Load(); err != nil {
		t.Fatalf("unexpected error with Storage settings unset: %v", err)
	}
}

func TestLoad_ReadsInternalTriggerSecret(t *testing.T) {
	t.Setenv("INTERNAL_TRIGGER_SECRET", "shh-trigger")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.InternalTriggerSecret != "shh-trigger" {
		t.Fatalf("got InternalTriggerSecret %q, want it read from the environment", cfg.InternalTriggerSecret)
	}
}

func TestLoad_InternalTriggerSecretIsOptionalAndHasNoDefault(t *testing.T) {
	t.Setenv("INTERNAL_TRIGGER_SECRET", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Empty must stay empty: an empty secret is what disables
	// POST /internal/jobs/process (fail closed), so no default may
	// ever be filled in here.
	if cfg.InternalTriggerSecret != "" {
		t.Fatalf("got InternalTriggerSecret %q, want empty", cfg.InternalTriggerSecret)
	}
}
