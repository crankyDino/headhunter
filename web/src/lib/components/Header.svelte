<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { auth } from "#lib/auth.svelte";
  import { supabase } from "#lib/supabase";

  const navItems = [
    { href: "/profiles", label: "Profiles" },
    { href: "/cvs", label: "CVs" },
    { href: "/settings", label: "Settings" },
  ];

  async function signOut() {
    await supabase.auth.signOut();
    await goto("/login");
  }
</script>

<!--
  Rendered from the root layout, so it's present on every route
  (dashboard, profiles, cvs, settings, terms, login) — not just the
  authenticated (app) group, which is what let the "logo always goes
  back to a bare login form" bug happen (nav only existed inside the
  authenticated branch, so logged-out/edge pages had none at all).
-->
<header class="relative z-10 border-b border-ink bg-surface">
  <div class="mx-auto flex max-w-4xl items-center justify-between px-4 py-3">
    <a href="/" class="text-lg font-extrabold tracking-tight">Headhunter</a>
    {#if auth.session}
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
    {:else if !auth.loading}
      <a href="/login" class="font-mono text-xs tracking-wide text-ink/70 uppercase underline">Sign in</a>
    {/if}
  </div>
</header>
