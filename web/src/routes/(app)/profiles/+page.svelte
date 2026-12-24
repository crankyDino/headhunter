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
  interface Role {
    Slug: string;
    Label: string;
  }

  const api = new ApiClient(PUBLIC_API_URL);

  let profiles: SearchProfile[] = $state([]);
  let loading = $state(true);
  let loadError = $state("");

  let newName = $state("");
  let newLocation = $state("");
  let newRoleText = $state("");
  let creating = $state(false);

  // Free text -> taxonomy mapping, shown for confirmation before it's
  // saved as RoleSlugs. The user picks which suggested roles to keep
  // (or none — the profile just has no role filter).
  let suggestedRoles: Role[] = $state([]);
  let confirmedSlugs: string[] = $state([]);
  let suggesting = $state(false);
  let suggestTimer: ReturnType<typeof setTimeout> | undefined;

  function onRoleTextInput() {
    clearTimeout(suggestTimer);
    suggestTimer = setTimeout(suggestRoles, 400);
  }

  async function suggestRoles() {
    if (!auth.session || !newRoleText.trim()) {
      suggestedRoles = [];
      confirmedSlugs = [];
      return;
    }
    suggesting = true;
    try {
      const result = await api.get<{ roles: Role[] }>(
        `/roles/suggest?q=${encodeURIComponent(newRoleText)}`,
        auth.session.access_token
      );
      suggestedRoles = result.roles ?? [];
      confirmedSlugs = suggestedRoles.map((r) => r.Slug);
    } catch {
      suggestedRoles = [];
    } finally {
      suggesting = false;
    }
  }

  function toggleRole(slug: string) {
    confirmedSlugs = confirmedSlugs.includes(slug)
      ? confirmedSlugs.filter((s) => s !== slug)
      : [...confirmedSlugs, slug];
  }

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
        role_slugs: confirmedSlugs,
      });
      newName = "";
      newLocation = "";
      newRoleText = "";
      suggestedRoles = [];
      confirmedSlugs = [];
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

  <form class="mb-8 flex flex-col gap-3 border border-ink bg-surface p-4" onsubmit={createProfile}>
    <div class="flex flex-wrap items-end gap-3">
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Name</span>
        <input class="border border-ink bg-surface px-3 py-2" bind:value={newName} placeholder="Backend Go roles" required />
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Location</span>
        <input class="border border-ink bg-surface px-3 py-2" bind:value={newLocation} placeholder="Cape Town" />
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">What role are you looking for?</span>
        <input
          class="border border-ink bg-surface px-3 py-2"
          bind:value={newRoleText}
          oninput={onRoleTextInput}
          placeholder="e.g. Senior backend developer"
        />
      </label>
      <button
        class="border border-ink bg-orange px-4 py-2 font-mono text-sm font-bold tracking-wide text-surface uppercase disabled:opacity-50"
        type="submit"
        disabled={creating}
      >
        New profile
      </button>
    </div>

    {#if suggesting}
      <p class="font-mono text-xs text-ink/60 uppercase">Matching against the role taxonomy…</p>
    {:else if suggestedRoles.length}
      <div>
        <p class="font-mono text-xs tracking-wide text-ink/70 uppercase">
          Matched roles — uncheck any that are wrong, this is what gets saved as the profile's role filter
        </p>
        <div class="mt-2 flex flex-wrap gap-2">
          {#each suggestedRoles as role (role.Slug)}
            <label class="flex items-center gap-2 border border-ink bg-ground px-2 py-1 font-mono text-xs uppercase">
              <input type="checkbox" checked={confirmedSlugs.includes(role.Slug)} onchange={() => toggleRole(role.Slug)} />
              {role.Label}
            </label>
          {/each}
        </div>
      </div>
    {:else if newRoleText.trim()}
      <p class="font-mono text-xs text-ink/60 uppercase">
        No taxonomy match — the profile will have no role filter (matches any role)
      </p>
    {/if}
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
