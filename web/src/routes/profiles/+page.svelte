<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { supabase } from "#lib/supabase";
  import { ApiClient } from "#lib/api";
  import { PUBLIC_API_URL } from "$app/env/public";

  interface SearchProfile {
    id: string;
    name: string;
    role_slugs?: string[];
    remote_types?: string[];
  }

  let profiles: SearchProfile[] = $state([]);
  let loading = $state(true);
  let loadError = $state("");

  const api = new ApiClient(PUBLIC_API_URL);

  onMount(async () => {
    const {
      data: { session },
    } = await supabase.auth.getSession();

    if (!session) {
      await goto("/");
      return;
    }

    try {
      const result = await api.get<SearchProfile[] | { profiles: SearchProfile[] }>(
        "/search-profiles",
        session.access_token
      );
      profiles = Array.isArray(result) ? result : result.profiles;
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }
  });

  async function signOut() {
    await supabase.auth.signOut();
    await goto("/");
  }
</script>

<div class="mx-auto max-w-2xl px-4 py-8">
  <div class="mb-6 flex items-center justify-between">
    <h1 class="text-2xl font-semibold">Your search profiles</h1>
    <button class="text-sm text-gray-500 underline" onclick={signOut}>Sign out</button>
  </div>

  {#if loading}
    <p class="text-gray-500">Loading…</p>
  {:else if loadError}
    <p class="text-red-600">{loadError}</p>
  {:else if profiles.length === 0}
    <p class="text-gray-500">No search profiles yet.</p>
  {:else}
    <ul class="flex flex-col gap-3">
      {#each profiles as profile (profile.id)}
        <li class="rounded border border-gray-200 p-4">
          <p class="font-medium">{profile.name}</p>
          {#if profile.role_slugs?.length}
            <p class="text-sm text-gray-500">{profile.role_slugs.join(", ")}</p>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>
