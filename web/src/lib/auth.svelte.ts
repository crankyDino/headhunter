import type { Session } from "@supabase/supabase-js";
import { supabase } from "./supabase";

/**
 * Reactive singleton auth state, shared across every authenticated
 * page via plain module import (not Svelte context — context set
 * inside an async onMount isn't reliably visible to children by the
 * time they initialize; a $state singleton sidesteps that entirely).
 */
class AuthState {
  session = $state<Session | null>(null);
  loading = $state(true);
}

export const auth = new AuthState();

supabase.auth.getSession().then(({ data }) => {
  auth.session = data.session;
  auth.loading = false;
});

supabase.auth.onAuthStateChange((_event, session) => {
  auth.session = session;
  auth.loading = false;
});
