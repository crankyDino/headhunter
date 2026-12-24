<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { auth } from "#lib/auth.svelte";
  import { supabase } from "#lib/supabase";
  import type { LayoutProps } from "./$types";

  let { children }: LayoutProps = $props();

  $effect(() => {
    if (!auth.loading && !auth.session) {
      goto("/");
    }
  });

  async function signOut() {
    await supabase.auth.signOut();
    await goto("/");
  }

  const navItems = [
    { href: "/profiles", label: "Profiles" },
    { href: "/cvs", label: "CVs" },
    { href: "/settings", label: "Settings" },
  ];
</script>

{#if auth.loading}
  <div class="bg-grain relative flex min-h-screen items-center justify-center bg-ground">
    <p class="relative z-10 font-mono text-sm text-ink/60 uppercase">Loading…</p>
  </div>
{:else if auth.session}
  <div class="bg-grain relative min-h-screen bg-ground">
    <header class="relative z-10 border-b border-ink bg-surface">
      <div class="mx-auto flex max-w-4xl items-center justify-between px-4 py-3">
        <p class="text-lg font-extrabold tracking-tight">Headhunter</p>
        <nav class="flex items-center gap-4">
          {#each navItems as item (item.href)}
            <a
              href={item.href}
              class="font-mono text-xs tracking-wide uppercase {page.url.pathname.startsWith(item.href)
                ? 'text-orange'
                : 'text-ink/70'}"
            >
              {item.label}
            </a>
          {/each}
          <button
            class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase"
            onclick={signOut}
          >
            Sign out
          </button>
        </nav>
      </div>
    </header>
    <main class="relative z-10 mx-auto max-w-4xl px-4 py-8">
      {@render children()}
    </main>
  </div>
{/if}
