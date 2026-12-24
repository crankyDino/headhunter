<script lang="ts">
  import { goto } from "$app/navigation";
  import { auth } from "#lib/auth.svelte";
  import { supabase } from "#lib/supabase";
  import { ApiClient } from "#lib/api";
  import { PUBLIC_API_URL } from "$app/env/public";

  const api = new ApiClient(PUBLIC_API_URL);

  let processingPaused = $state(false);
  let autoApplyGranted = $state(false);
  let loading = $state(true);
  let error = $state("");
  let confirmingDelete = $state(false);

  async function load() {
    if (!auth.session) return;
    try {
      const settings = await api.get<{ processing_paused: boolean }>(
        "/me/settings",
        auth.session.access_token
      );
      processingPaused = settings.processing_paused;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (auth.session) load();
  });

  async function togglePaused() {
    if (!auth.session) return;
    const next = !processingPaused;
    try {
      const settings = await api.patch<{ processing_paused: boolean }>(
        "/me/settings",
        auth.session.access_token,
        { processing_paused: next }
      );
      processingPaused = settings.processing_paused;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function toggleAutoApplyConsent() {
    if (!auth.session) return;
    const action = autoApplyGranted ? "revoke" : "grant";
    try {
      const resp = await api.post<{ granted: boolean }>(
        `/me/consents/auto_apply/${action}`,
        auth.session.access_token,
        {}
      );
      autoApplyGranted = resp.granted;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function exportData() {
    if (!auth.session) return;
    try {
      const data = await api.get("/me/export", auth.session.access_token);
      const blob = new Blob([JSON.stringify(data, null, 2)], { type: "application/json" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = "headhunter-export.json";
      a.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function deleteAccount() {
    if (!auth.session) return;
    try {
      await api.del("/me", auth.session.access_token);
      await supabase.auth.signOut();
      await goto("/");
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }
</script>

<div>
  <div class="mb-8 border-b border-ink pb-4">
    <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">Headhunter / Settings</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Settings</h1>
  </div>

  {#if error}
    <p class="mb-4 border border-ink bg-orange px-3 py-2 font-mono text-sm text-surface">{error}</p>
  {/if}

  {#if loading}
    <p class="font-mono text-sm text-ink/60 uppercase">Loading…</p>
  {:else}
    <section class="mb-6 flex items-center justify-between border border-ink bg-surface p-4">
      <div>
        <p class="font-bold">Pause processing</p>
        <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">
          Stops scoring, email and auto-apply without deleting your account.
        </p>
      </div>
      <button
        class="border border-ink px-4 py-2 font-mono text-xs font-bold tracking-wide uppercase {processingPaused
          ? 'bg-orange text-surface'
          : 'bg-surface text-ink'}"
        onclick={togglePaused}
      >
        {processingPaused ? "Paused" : "Active"}
      </button>
    </section>

    <section class="mb-6 flex items-center justify-between border border-ink bg-surface p-4">
      <div>
        <p class="font-bold">Auto-apply consent</p>
        <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">
          Not yet used (v1.1 feature) — consent can be granted/revoked now, re-checked at submit time.
        </p>
      </div>
      <button
        class="border border-ink px-4 py-2 font-mono text-xs font-bold tracking-wide uppercase {autoApplyGranted
          ? 'bg-green text-surface'
          : 'bg-surface text-ink'}"
        onclick={toggleAutoApplyConsent}
      >
        {autoApplyGranted ? "Granted" : "Not granted"}
      </button>
    </section>

    <section class="mb-6 flex items-center justify-between border border-ink bg-surface p-4">
      <div>
        <p class="font-bold">Export my data</p>
        <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">
          Download all CVs and search profiles as JSON.
        </p>
      </div>
      <button
        class="border border-ink bg-surface px-4 py-2 font-mono text-xs font-bold tracking-wide text-ink uppercase"
        onclick={exportData}
      >
        Export
      </button>
    </section>

    <section class="border border-ink bg-surface p-4">
      <p class="font-bold">Delete account</p>
      <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">
        Hard-deletes every row, storage object and queue job tied to you. Cannot be undone.
      </p>
      {#if !confirmingDelete}
        <button
          class="mt-3 border border-ink bg-orange px-4 py-2 font-mono text-xs font-bold tracking-wide text-surface uppercase"
          onclick={() => (confirmingDelete = true)}
        >
          Delete my account
        </button>
      {:else}
        <div class="mt-3 flex items-center gap-2">
          <button
            class="border border-ink bg-orange px-4 py-2 font-mono text-xs font-bold tracking-wide text-surface uppercase"
            onclick={deleteAccount}
          >
            Confirm delete
          </button>
          <button
            class="border border-ink bg-surface px-4 py-2 font-mono text-xs tracking-wide text-ink uppercase"
            onclick={() => (confirmingDelete = false)}
          >
            Cancel
          </button>
        </div>
      {/if}
    </section>
  {/if}
</div>
