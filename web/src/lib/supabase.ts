import { createClient } from "@supabase/supabase-js";
import { PUBLIC_SUPABASE_URL, PUBLIC_SUPABASE_ANON_KEY } from "$app/env/public";

// Browser-side Supabase client — the anon key is safe for client
// exposure by design (Supabase, gated entirely by RLS). Auth only;
// all real data access goes through the Go API (see lib/api.ts),
// never direct Supabase table reads from this app.
export const supabase = createClient(PUBLIC_SUPABASE_URL, PUBLIC_SUPABASE_ANON_KEY);
