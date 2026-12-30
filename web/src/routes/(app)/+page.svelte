<script lang="ts">
  import { auth } from "#lib/auth.svelte";
  import { ApiClient } from "#lib/api";
  import { PUBLIC_API_URL } from "$app/env/public";

  interface SearchProfile {
    ID: string;
    Name: string;
  }
  interface SourceCompany {
    ID: string;
    Platform: string;
    CompanySlug: string;
    Enabled: boolean;
  }
  interface IngestResult {
    platform: string;
    company_slug: string;
    stored: number;
    flagged: number;
    error?: string;
  }

  const api = new ApiClient(PUBLIC_API_URL);

  let profiles: SearchProfile[] = $state([]);
  let sources: SourceCompany[] = $state([]);
  let loading = $state(true);
  let loadError = $state("");

  let pulling = $state(false);
  let pullResults: IngestResult[] | null = $state(null);
  let pullError = $state("");

  async function loadOverview() {
    if (!auth.session) return;
    loading = true;
    try {
      const [profilesResult, sourcesResult] = await Promise.all([
        api.get<{ profiles: SearchProfile[] }>("/search-profiles", auth.session.access_token),
        api.get<{ companies: SourceCompany[] }>("/source-companies", auth.session.access_token),
      ]);
      profiles = profilesResult.profiles ?? [];
      sources = sourcesResult.companies ?? [];
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (auth.session) loadOverview();
  });

  async function pullNow() {
    if (!auth.session) return;
    pulling = true;
    pullError = "";
    pullResults = null;
    try {
      const result = await api.post<{ results: IngestResult[] }>("/ingest", auth.session.access_token, {});
      pullResults = result.results ?? [];
    } catch (err) {
      pullError = err instanceof Error ? err.message : String(err);
    } finally {
      pulling = false;
    }
  }
</script>

<div>
  <div class="mb-8 flex items-end justify-between border-b border-ink pb-4">
    <div>
      <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">Headhunter</p>
      <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Dashboard</h1>
    </div>
    <button
      class="border border-ink bg-orange px-4 py-2 font-mono text-sm font-bold tracking-wide text-surface uppercase disabled:opacity-50"
      onclick={pullNow}
      disabled={pulling}
    >
      {pulling ? "Pulling…" : "Pull now"}
    </button>
  </div>

  {#if pullError}
    <p class="mb-6 border border-ink bg-orange px-3 py-2 font-mono text-sm text-surface">{pullError}</p>
  {/if}
  {#if pullResults}
    <div class="mb-8 border border-ink bg-surface p-4">
      <p class="font-mono text-xs tracking-wide text-ink/70 uppercase">Pull results</p>
      <ul class="mt-2 flex flex-col gap-1">
        {#each pullResults as r (r.platform + r.company_slug)}
          <li class="font-mono text-xs">
            {r.platform}/{r.company_slug}:
            {#if r.error}
              <span class="text-orange">{r.error}</span>
            {:else}
              {r.stored} stored, {r.flagged} flagged
            {/if}
          </li>
        {/each}
      </ul>
    </div>
  {/if}

  {#if loading}
    <p class="font-mono text-sm text-ink/60 uppercase">Loading…</p>
  {:else if loadError}
    <p class="border border-ink bg-orange px-3 py-2 font-mono text-sm text-surface">{loadError}</p>
  {:else}
    <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
      <div class="border border-ink bg-surface p-4">
        <p class="font-mono text-xs tracking-wide text-ink/70 uppercase">Search profiles ({profiles.length})</p>
        {#if profiles.length === 0}
          <p class="mt-2 font-mono text-xs text-ink/60 uppercase">
            None yet — <a href="/profiles" class="underline">create one</a>.
          </p>
        {:else}
          <ul class="mt-2 flex flex-col gap-1">
            {#each profiles as p (p.ID)}
              <li>
                <a href="/profiles/{p.ID}/feed" class="font-mono text-sm underline">{p.Name}</a>
              </li>
            {/each}
          </ul>
        {/if}
        <a href="/profiles" class="mt-3 inline-block font-mono text-xs tracking-wide text-ink/70 uppercase underline">
          Manage profiles →
        </a>
      </div>

      <div class="border border-ink bg-surface p-4">
        <p class="font-mono text-xs tracking-wide text-ink/70 uppercase">
          Sources ({sources.filter((s) => s.Enabled).length}/{sources.length} enabled)
        </p>
        {#if sources.length === 0}
          <p class="mt-2 font-mono text-xs text-ink/60 uppercase">
            None configured — add one with <code>cmd/ingest -add</code>.
          </p>
        {:else}
          <ul class="mt-2 flex flex-col gap-1">
            {#each sources as s (s.ID)}
              <li class="font-mono text-xs {s.Enabled ? '' : 'text-ink/40 line-through'}">
                {s.Platform}/{s.CompanySlug}
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    </div>
  {/if}
</div>
