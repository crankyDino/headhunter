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

<div class="mx-auto flex min-h-screen max-w-sm flex-col justify-center gap-4 px-4">
  <h1 class="text-2xl font-semibold">Headhunter</h1>
  <form class="flex flex-col gap-3" onsubmit={submit}>
    <input
      class="rounded border border-gray-300 px-3 py-2"
      type="email"
      placeholder="email"
      bind:value={email}
      required
    />
    <input
      class="rounded border border-gray-300 px-3 py-2"
      type="password"
      placeholder="password"
      bind:value={password}
      required
    />
    {#if error}
      <p class="text-sm text-red-600">{error}</p>
    {/if}
    <button
      class="rounded bg-black px-3 py-2 text-white disabled:opacity-50"
      type="submit"
      disabled={busy}
    >
      {mode === "signin" ? "Sign in" : "Sign up"}
    </button>
  </form>
  <button
    class="text-sm text-gray-500 underline"
    type="button"
    onclick={() => (mode = mode === "signin" ? "signup" : "signin")}
  >
    {mode === "signin" ? "Need an account? Sign up" : "Already have an account? Sign in"}
  </button>
</div>
