import { defineEnvVars } from "@sveltejs/kit/env";

// SvelteKit 3's explicit env system (replaces the old $env/static/public
// implicit-prefix-scan convention) — see
// https://svelte.dev/docs/kit/$app-env for the current docs.
export const variables = defineEnvVars({
  PUBLIC_SUPABASE_URL: { public: true, static: true },
  PUBLIC_SUPABASE_ANON_KEY: { public: true, static: true },
  PUBLIC_API_URL: { public: true, static: true },
});
