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
    MinSalary?: number | null;
    Keywords?: string[];
    Exclusions?: string[];
  }
  interface Role {
    Slug: string;
    Label: string;
  }

  const REMOTE_TYPES = ["remote", "hybrid", "onsite", "unknown"];

  const api = new ApiClient(PUBLIC_API_URL);

  let profiles: SearchProfile[] = $state([]);
  let loading = $state(true);
  let loadError = $state("");

  // Shared by both create and edit — editingID null means "creating a
  // new profile"; otherwise it's the ID being PATCHed.
  let editingID: string | null = $state(null);
  let name = $state("");
  let location = $state("");
  let roleText = $state("");
  let remoteTypes: string[] = $state([]);
  let minSalary = $state("");
  let keywordsText = $state("");
  let exclusionsText = $state("");
  let submitting = $state(false);

  // Free text -> taxonomy mapping, shown for confirmation before it's
  // saved as RoleSlugs. The user picks which suggested roles to keep
  // (or none — the profile just has no role filter). When editing, the
  // profile's existing RoleSlugs seed this directly (see startEdit) so
  // they aren't lost just by opening the edit form.
  let suggestedRoles: Role[] = $state([]);
  let confirmedSlugs: string[] = $state([]);
  let suggesting = $state(false);
  let suggestTimer: ReturnType<typeof setTimeout> | undefined;

  function onRoleTextInput() {
    clearTimeout(suggestTimer);
    suggestTimer = setTimeout(suggestRoles, 400);
  }

  async function suggestRoles() {
    if (!auth.session || !roleText.trim()) {
      suggestedRoles = [];
      return;
    }
    suggesting = true;
    try {
      const result = await api.get<{ roles: Role[] }>(
        `/roles/suggest?q=${encodeURIComponent(roleText)}`,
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

  function toggleRemoteType(t: string) {
    remoteTypes = remoteTypes.includes(t) ? remoteTypes.filter((x) => x !== t) : [...remoteTypes, t];
  }

  function splitCSV(s: string): string[] {
    return s
      .split(",")
      .map((x) => x.trim())
      .filter(Boolean);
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

  function resetForm() {
    editingID = null;
    name = "";
    location = "";
    roleText = "";
    remoteTypes = [];
    minSalary = "";
    keywordsText = "";
    exclusionsText = "";
    suggestedRoles = [];
    confirmedSlugs = [];
  }

  function startEdit(profile: SearchProfile) {
    editingID = profile.ID;
    name = profile.Name;
    location = profile.Location ?? "";
    roleText = "";
    remoteTypes = profile.RemoteTypes ? [...profile.RemoteTypes] : [];
    minSalary = profile.MinSalary != null ? String(profile.MinSalary) : "";
    keywordsText = (profile.Keywords ?? []).join(", ");
    exclusionsText = (profile.Exclusions ?? []).join(", ");
    suggestedRoles = [];
    confirmedSlugs = profile.RoleSlugs ? [...profile.RoleSlugs] : [];
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  async function submitProfile(e: Event) {
    e.preventDefault();
    if (!auth.session || !name.trim()) return;
    submitting = true;
    try {
      const body = {
        name,
        location,
        role_slugs: confirmedSlugs,
        remote_types: remoteTypes,
        min_salary: minSalary.trim() === "" ? null : Number(minSalary),
        keywords: splitCSV(keywordsText),
        exclusions: splitCSV(exclusionsText),
      };
      if (editingID) {
        await api.patch(`/search-profiles/${editingID}`, auth.session.access_token, body);
      } else {
        await api.post("/search-profiles", auth.session.access_token, body);
      }
      resetForm();
      await loadProfiles();
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      submitting = false;
    }
  }

  async function deleteProfile(id: string) {
    if (!auth.session) return;
    if (!confirm("Delete this search profile? This can't be undone.")) return;
    try {
      await api.del(`/search-profiles/${id}`, auth.session.access_token);
      if (editingID === id) resetForm();
      await loadProfiles();
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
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

  <form class="mb-8 flex flex-col gap-3 border border-ink bg-surface p-4" onsubmit={submitProfile}>
    <p class="font-mono text-xs tracking-wide text-orange uppercase">
      {editingID ? "Editing profile" : "New profile"}
    </p>
    <div class="flex flex-wrap items-end gap-3">
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Name</span>
        <input class="border border-ink bg-surface px-3 py-2" bind:value={name} placeholder="Backend Go roles" required />
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Location</span>
        <input class="border border-ink bg-surface px-3 py-2" bind:value={location} placeholder="Cape Town" />
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Min salary</span>
        <input class="border border-ink bg-surface px-3 py-2" type="number" min="0" bind:value={minSalary} placeholder="e.g. 600000" />
      </label>
    </div>

    <div class="flex flex-wrap items-end gap-3">
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">What role are you looking for?</span>
        <input
          class="border border-ink bg-surface px-3 py-2"
          bind:value={roleText}
          oninput={onRoleTextInput}
          placeholder="e.g. Backend Engineer"
        />
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Keywords (comma-separated)</span>
        <input class="border border-ink bg-surface px-3 py-2" bind:value={keywordsText} placeholder="go, postgres" />
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Exclusions (comma-separated)</span>
        <input class="border border-ink bg-surface px-3 py-2" bind:value={exclusionsText} placeholder="php" />
      </label>
    </div>

    <div>
      <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Remote type</span>
      <div class="mt-1 flex flex-wrap gap-3">
        {#each REMOTE_TYPES as t (t)}
          <label class="flex items-center gap-2 font-mono text-xs uppercase">
            <input type="checkbox" checked={remoteTypes.includes(t)} onchange={() => toggleRemoteType(t)} />
            {t}
          </label>
        {/each}
      </div>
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
    {:else if roleText.trim()}
      <p class="font-mono text-xs text-ink/60 uppercase">
        No taxonomy match — the profile will have no role filter (matches any role)
      </p>
    {:else if confirmedSlugs.length}
      <p class="font-mono text-xs tracking-wide text-ink/70 uppercase">
        Current roles: {confirmedSlugs.join(", ")} — type above to change
      </p>
    {/if}

    <div class="flex items-center gap-3">
      <button
        class="border border-ink bg-orange px-4 py-2 font-mono text-sm font-bold tracking-wide text-surface uppercase disabled:opacity-50"
        type="submit"
        disabled={submitting}
      >
        {editingID ? "Save changes" : "New profile"}
      </button>
      {#if editingID}
        <button
          class="border border-ink bg-surface px-4 py-2 font-mono text-xs tracking-wide text-ink uppercase"
          type="button"
          onclick={resetForm}
        >
          Cancel
        </button>
      {/if}
    </div>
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
        <li class="flex items-start justify-between gap-4 border border-ink bg-surface p-4">
          <div>
            <a href="/profiles/{profile.ID}/feed" class="text-lg font-bold tracking-tight underline">
              {profile.Name}
            </a>
            <p class="mt-1 font-mono text-xs tracking-wide text-ink/70 uppercase">
              {#if profile.RoleSlugs?.length}{profile.RoleSlugs.join(" · ")}{:else}any role{/if}
              {#if profile.Location} · {profile.Location}{/if}
              {#if profile.MinSalary} · min {profile.MinSalary}{/if}
            </p>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <button
              class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase"
              onclick={() => startEdit(profile)}
            >
              Edit
            </button>
            <button
              class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase"
              onclick={() => deleteProfile(profile.ID)}
            >
              Delete
            </button>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</div>
