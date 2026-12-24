<script lang="ts">
  import { auth } from "#lib/auth.svelte";
  import { ApiClient } from "#lib/api";
  import { PUBLIC_API_URL } from "$app/env/public";

  interface SearchProfile {
    ID: string;
    Name: string;
    RoleSlugs?: string[];
    Location?: string;
    RemoteTypes?: string[];
  }

  const api = new ApiClient(PUBLIC_API_URL);

  let profiles: SearchProfile[] = $state([]);
  let loading = $state(true);
  let loadError = $state("");

  let newName = $state("");
  let newLocation = $state("");
  let creating = $state(false);

  async function loadProfiles() {
    if (!auth.session) return;
    loading = true;
    try {
      const result = await api.get<{ profiles: SearchProfile[] }>(
        "/search-profiles",
        auth.session.access_token
      );
      profiles = result.profiles ?? [];
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (auth.session) loadProfiles();
  });

  async function createProfile(e: Event) {
    e.preventDefault();
    if (!auth.session || !newName.trim()) return;
    creating = true;
    try {
      await api.post("/search-profiles", auth.session.access_token, {
        name: newName,
        location: newLocation,
      });
      newName = "";
      newLocation = "";
      await loadProfiles();
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      creating = false;
    }
  }
</script>

<div>
  <div class="mb-8 flex items-end justify-between border-b border-ink pb-4">
    <div>
      <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">Headhunter / Feed</p>
      <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Search profiles</h1>
    </div>
  </div>

  <form class="mb-8 flex flex-wrap items-end gap-3 border border-ink bg-surface p-4" onsubmit={createProfile}>
    <label class="flex flex-col gap-1">
      <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Name</span>
      <input class="border border-ink bg-surface px-3 py-2" bind:value={newName} placeholder="Backend Go roles" required />
    </label>
    <label class="flex flex-col gap-1">
      <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Location</span>
      <input class="border border-ink bg-surface px-3 py-2" bind:value={newLocation} placeholder="Cape Town" />
    </label>
    <button
      class="border border-ink bg-orange px-4 py-2 font-mono text-sm font-bold tracking-wide text-surface uppercase disabled:opacity-50"
      type="submit"
      disabled={creating}
    >
      New profile
    </button>
  </form>

  {#if loading}
    <p class="font-mono text-sm text-ink/60 uppercase">Loading…</p>
  {:else if loadError}
    <p class="border border-ink bg-orange px-3 py-2 font-mono text-sm text-surface">{loadError}</p>
  {:else if profiles.length === 0}
    <p class="font-mono text-sm text-ink/60 uppercase">No search profiles yet.</p>
  {:else}
    <ul class="flex flex-col gap-3">
      {#each profiles as profile (profile.ID)}
        <li class="border border-ink bg-surface p-4">
          <a href="/profiles/{profile.ID}/feed" class="text-lg font-bold tracking-tight underline">
            {profile.Name}
          </a>
          <p class="mt-1 font-mono text-xs tracking-wide text-ink/70 uppercase">
            {#if profile.RoleSlugs?.length}{profile.RoleSlugs.join(" · ")}{:else}any role{/if}
            {#if profile.Location} · {profile.Location}{/if}
          </p>
        </li>
      {/each}
    </ul>
  {/if}
</div>
