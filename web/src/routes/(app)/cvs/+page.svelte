<script lang="ts">
  import { auth } from "#lib/auth.svelte";
  import { ApiClient } from "#lib/api";
  import { PUBLIC_API_URL } from "$app/env/public";

  interface CV {
    ID: string;
    Label: string;
    IsMaster: boolean;
  }
  interface CVTemplate {
    id: string;
    name: string;
    type: string;
  }

  const api = new ApiClient(PUBLIC_API_URL);

  let cvs: CV[] = $state([]);
  let templates: CVTemplate[] = $state([]);
  let loading = $state(true);
  let loadError = $state("");

  let newLabel = $state("");
  let newIsMaster = $state(false);
  let creatingCV = $state(false);

  let templateName = $state("");
  let templateType: "handlebars" | "plain_text" = $state("plain_text");
  let templateFile: FileList | undefined = $state();
  let uploadingTemplate = $state(false);

  async function load() {
    if (!auth.session) return;
    loading = true;
    try {
      const [cvResult, templateResult] = await Promise.all([
        api.get<{ cvs: CV[] }>("/cvs", auth.session.access_token),
        api.get<{ templates: CVTemplate[] }>("/cv-templates", auth.session.access_token),
      ]);
      cvs = cvResult.cvs ?? [];
      templates = templateResult.templates ?? [];
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (auth.session) load();
  });

  async function createCV(e: Event) {
    e.preventDefault();
    if (!auth.session || !newLabel.trim()) return;
    creatingCV = true;
    try {
      await api.post("/cvs", auth.session.access_token, { label: newLabel, is_master: newIsMaster });
      newLabel = "";
      newIsMaster = false;
      await load();
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      creatingCV = false;
    }
  }

  async function uploadTemplate(e: Event) {
    e.preventDefault();
    if (!auth.session || !templateFile?.[0] || !templateName.trim()) return;
    uploadingTemplate = true;
    try {
      const form = new FormData();
      form.set("name", templateName);
      form.set("template_type", templateType);
      form.set("file", templateFile[0]);
      await api.postForm("/cv-templates", auth.session.access_token, form);
      templateName = "";
      templateFile = undefined;
      await load();
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      uploadingTemplate = false;
    }
  }
</script>

<div>
  <div class="mb-8 border-b border-ink pb-4">
    <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">Headhunter / CVs</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">CV library</h1>
  </div>

  {#if loadError}
    <p class="mb-4 border border-ink bg-orange px-3 py-2 font-mono text-sm text-surface">{loadError}</p>
  {/if}

  <section class="mb-10">
    <h2 class="mb-3 font-mono text-xs tracking-wide text-ink/70 uppercase">Your CVs (max 1 master + 4 supplementary)</h2>
    <form class="mb-4 flex flex-wrap items-end gap-3 border border-ink bg-surface p-4" onsubmit={createCV}>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Label</span>
        <input class="border border-ink bg-surface px-3 py-2" bind:value={newLabel} placeholder="My master CV" required />
      </label>
      <label class="flex items-center gap-2 pb-2 font-mono text-xs tracking-wide text-ink/70 uppercase">
        <input type="checkbox" bind:checked={newIsMaster} />
        Master CV
      </label>
      <button
        class="border border-ink bg-orange px-4 py-2 font-mono text-sm font-bold tracking-wide text-surface uppercase disabled:opacity-50"
        type="submit"
        disabled={creatingCV}
      >
        New CV
      </button>
    </form>
    {#if loading}
      <p class="font-mono text-sm text-ink/60 uppercase">Loading…</p>
    {:else if cvs.length === 0}
      <p class="font-mono text-sm text-ink/60 uppercase">No CVs yet.</p>
    {:else}
      <ul class="flex flex-col gap-2">
        {#each cvs as cv (cv.ID)}
          <li class="flex items-center gap-2 border border-ink bg-surface px-4 py-2">
            <span class="font-bold">{cv.Label}</span>
            {#if cv.IsMaster}
              <span class="border border-ink bg-green px-2 py-0.5 font-mono text-xs tracking-wide text-surface uppercase">master</span>
            {/if}
            <a
              href="/cvs/{cv.ID}"
              class="ml-auto border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase"
            >
              Edit content
            </a>
          </li>
        {/each}
      </ul>
    {/if}
  </section>

  <section>
    <h2 class="mb-3 font-mono text-xs tracking-wide text-ink/70 uppercase">CV templates</h2>
    <form class="mb-4 flex flex-wrap items-end gap-3 border border-ink bg-surface p-4" onsubmit={uploadTemplate}>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Name</span>
        <input class="border border-ink bg-surface px-3 py-2" bind:value={templateName} placeholder="ATS plain" required />
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">Type</span>
        <select class="border border-ink bg-surface px-3 py-2" bind:value={templateType}>
          <option value="plain_text">Plain text (ATS)</option>
          <option value="handlebars">Handlebars (styled PDF)</option>
        </select>
      </label>
      <label class="flex flex-col gap-1">
        <span class="font-mono text-xs tracking-wide text-ink/70 uppercase">File</span>
        <input class="border border-ink bg-surface px-3 py-2" type="file" bind:files={templateFile} required />
      </label>
      <button
        class="border border-ink bg-orange px-4 py-2 font-mono text-sm font-bold tracking-wide text-surface uppercase disabled:opacity-50"
        type="submit"
        disabled={uploadingTemplate}
      >
        Upload
      </button>
    </form>
    {#if templates.length === 0}
      <p class="font-mono text-sm text-ink/60 uppercase">No templates uploaded yet.</p>
    {:else}
      <ul class="flex flex-col gap-2">
        {#each templates as t (t.id)}
          <li class="flex items-center gap-2 border border-ink bg-surface px-4 py-2">
            <span class="font-bold">{t.name}</span>
            <span class="font-mono text-xs tracking-wide text-ink/60 uppercase">{t.type}</span>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
</div>
