<script lang="ts">
  import { goto } from "$app/navigation";
  import { auth } from "#lib/auth.svelte";
  import type { LayoutProps } from "./$types";

  let { children }: LayoutProps = $props();

  // Header/footer live in the root layout now (present on every route,
  // not just this authenticated group) — this layout only gates access.
  // Redirect target is /login, not "/": "/" is itself inside this same
  // authenticated group now (it's the dashboard), so redirecting
  // unauthenticated visitors back to "/" would just bounce them here
  // again.
  $effect(() => {
    if (!auth.loading && !auth.session) {
      goto("/login");
    }
  });
</script>

{#if auth.loading}
  <p class="font-mono text-sm text-ink/60 uppercase">Loading…</p>
{:else if auth.session}
  {@render children()}
{/if}
