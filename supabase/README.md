# supabase/

Migrations and RLS policies for the managed Supabase project. No local Supabase instance (see [ADR-0003](../docs/adr/0003-sqlc-and-managed-supabase.md)).

- `migrations/` — one SQL file per migration, applied to the Supabase project via the Supabase CLI or dashboard. This is the source of truth for the live schema.
- `api/internal/infrastructure/db/schema.sql` must be kept in sync with these migrations — it's what `sqlc` reads to generate Go code, and it should never drift from what's actually applied to Supabase.

Empty until Slice 1 (schema + RLS).
