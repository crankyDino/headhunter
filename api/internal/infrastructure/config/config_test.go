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
