<script lang="ts">
  import { goto } from "$app/navigation";
  import { supabase } from "#lib/supabase";

  let email = $state("");
  let password = $state("");
  let mode: "signin" | "signup" = $state("signin");
  let error = $state("");
  let busy = $state(false);

  async function submit(e: Event) {
    e.preventDefault();
    error = "";
    busy = true;
    try {
      const { error: authError } =
        mode === "signin"
          ? await supabase.auth.signInWithPassword({ email, password })
          : await supabase.auth.signUp({ email, password });

      if (authError) {
        error = authError.message;
        return;
      }
      if (mode === "signup") {
        error = "Check your email to confirm your account, then sign in.";
        mode = "signin";
        return;
      }
      await goto("/profiles");
    } finally {
      busy = false;
    }
  }
</script>

<div class="bg-grain relative flex min-h-screen items-center justify-center bg-ground px-4">
  <div class="relative z-10 w-full max-w-sm border border-ink bg-surface p-8">
    <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">Headhunter / Access</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Sign in</h1>

    <form class="mt-6 flex flex-col gap-4" onsubmit={submit}>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Email</span>
        <input
          class="border border-ink bg-surface px-3 py-2 focus:outline-2 focus:outline-offset-2 focus:outline-orange"
          type="email"
          bind:value={email}
          required
        />
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Password</span>
        <input
          class="border border-ink bg-surface px-3 py-2 focus:outline-2 focus:outline-offset-2 focus:outline-orange"
          type="password"
          bind:value={password}
          required
        />
      </label>

      {#if error}
        <p class="border border-ink bg-orange px-3 py-2 font-mono text-sm text-surface">{error}</p>
      {/if}

      <button
        class="border border-ink bg-orange px-4 py-2 font-mono text-sm font-bold tracking-wide text-surface uppercase disabled:opacity-50"
        type="submit"
        disabled={busy}
      >
        {mode === "signin" ? "Sign in" : "Sign up"}
      </button>
    </form>

    <button
      class="mt-4 font-mono text-xs tracking-wide text-ink/70 uppercase underline"
      type="button"
      onclick={() => (mode = mode === "signin" ? "signup" : "signin")}
    >
      {mode === "signin" ? "Need an account? Sign up" : "Already have an account? Sign in"}
    </button>
  </div>
</div>
