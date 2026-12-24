<script lang="ts">
  import { page } from "$app/state";
  import { auth } from "#lib/auth.svelte";
  import { ApiClient } from "#lib/api";
  import { PUBLIC_API_URL } from "$app/env/public";

  interface ExperienceEntry {
    Employer: string;
    Title: string;
    StartDate: string;
    EndDate: string;
    Bullets: string[];
  }
  interface EducationEntry {
    Institution: string;
    Degree: string;
    Field: string;
    StartDate: string;
    EndDate: string;
  }
  interface Contact {
    Name: string;
    Email: string;
    Phone: string;
    Address: string;
  }
  interface CV {
    ID: string;
    Label: string;
    IsMaster: boolean;
    Contact: Contact;
    Summary: string;
    Experience: ExperienceEntry[] | null;
    Education: EducationEntry[] | null;
    Skills: string[] | null;
  }

  const cvId = page.params.id;
  const api = new ApiClient(PUBLIC_API_URL);

  let cv: CV | undefined = $state();
  let loading = $state(true);
  let loadError = $state("");
  let saving = $state(false);
  let saveMessage = $state("");

  let contact: Contact = $state({ Name: "", Email: "", Phone: "", Address: "" });
  let summary = $state("");
  let experience: ExperienceEntry[] = $state([]);
  let education: EducationEntry[] = $state([]);
  let skillsText = $state("");

  async function load() {
    if (!auth.session) return;
    loading = true;
    try {
      const result = await api.get<{ cv: CV }>(`/cvs/${cvId}`, auth.session.access_token);
      const loaded = result.cv;
      cv = loaded;
      contact = loaded.Contact ?? { Name: "", Email: "", Phone: "", Address: "" };
      summary = loaded.Summary ?? "";
      experience = loaded.Experience ?? [];
      education = loaded.Education ?? [];
      skillsText = (loaded.Skills ?? []).join(", ");
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (auth.session) load();
  });

  function addExperience() {
    experience = [...experience, { Employer: "", Title: "", StartDate: "", EndDate: "", Bullets: [""] }];
  }
  function removeExperience(i: number) {
    experience = experience.filter((_, idx) => idx !== i);
  }
  function addBullet(i: number) {
    experience[i].Bullets = [...experience[i].Bullets, ""];
  }
  function removeBullet(i: number, j: number) {
    experience[i].Bullets = experience[i].Bullets.filter((_, idx) => idx !== j);
  }
  function addEducation() {
    education = [...education, { Institution: "", Degree: "", Field: "", StartDate: "", EndDate: "" }];
  }
  function removeEducation(i: number) {
    education = education.filter((_, idx) => idx !== i);
  }

  async function save(e: Event) {
    e.preventDefault();
    if (!auth.session) return;
    saving = true;
    saveMessage = "";
    try {
      const skills = skillsText
        .split(",")
        .map((s) => s.trim())
        .filter(Boolean);
      await api.patch(`/cvs/${cvId}/content`, auth.session.access_token, {
        summary,
        experience,
        education,
        skills,
        contact,
      });
      saveMessage = "Saved.";
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    } finally {
      saving = false;
    }
  }
</script>

<div>
  <div class="mb-8 border-b border-ink pb-4">
    <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">Headhunter / CVs</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">{cv?.Label ?? "Edit CV"}</h1>
  </div>

  {#if loadError}
    <p class="mb-4 border border-ink bg-orange px-3 py-2 font-mono text-sm text-surface">{loadError}</p>
  {/if}

  {#if loading}
    <p class="font-mono text-sm text-ink/60 uppercase">Loading…</p>
  {:else if cv}
    <form class="flex flex-col gap-6" onsubmit={save}>
      <section class="border border-ink bg-surface p-4">
        <h2 class="mb-3 font-mono text-xs tracking-wide text-ink/70 uppercase">Contact</h2>
        <div class="flex flex-wrap gap-3">
          <input class="border border-ink bg-surface px-3 py-2" bind:value={contact.Name} placeholder="Name" />
          <input class="border border-ink bg-surface px-3 py-2" bind:value={contact.Email} placeholder="Email" type="email" />
          <input class="border border-ink bg-surface px-3 py-2" bind:value={contact.Phone} placeholder="Phone" />
          <input class="border border-ink bg-surface px-3 py-2" bind:value={contact.Address} placeholder="Address" />
        </div>
      </section>

      <section class="border border-ink bg-surface p-4">
        <h2 class="mb-3 font-mono text-xs tracking-wide text-ink/70 uppercase">Summary</h2>
        <textarea class="w-full border border-ink bg-surface px-3 py-2" rows="3" bind:value={summary}></textarea>
      </section>

      <section class="border border-ink bg-surface p-4">
        <h2 class="mb-3 font-mono text-xs tracking-wide text-ink/70 uppercase">Skills (comma-separated)</h2>
        <input class="w-full border border-ink bg-surface px-3 py-2" bind:value={skillsText} placeholder="Go, Postgres, Kubernetes" />
      </section>

      <section class="border border-ink bg-surface p-4">
        <div class="mb-3 flex items-center justify-between">
          <h2 class="font-mono text-xs tracking-wide text-ink/70 uppercase">Experience</h2>
          <button
            type="button"
            class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase"
            onclick={addExperience}
          >
            Add entry
          </button>
        </div>
        <div class="flex flex-col gap-4">
          {#each experience as entry, i (i)}
            <div class="border border-ink/40 bg-ground p-3">
              <div class="flex flex-wrap gap-3">
                <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.Employer} placeholder="Employer" />
                <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.Title} placeholder="Title" />
                <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.StartDate} placeholder="Start (e.g. 2020)" />
                <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.EndDate} placeholder="End (e.g. 2024 or blank)" />
                <button
                  type="button"
                  class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-orange uppercase"
                  onclick={() => removeExperience(i)}
                >
                  Remove
                </button>
              </div>
              <div class="mt-3 flex flex-col gap-2">
                {#each entry.Bullets as _bullet, j (j)}
                  <div class="flex gap-2">
                    <input class="flex-1 border border-ink bg-surface px-3 py-2" bind:value={entry.Bullets[j]} placeholder="Bullet point" />
                    <button
                      type="button"
                      class="border border-ink bg-surface px-2 font-mono text-xs text-orange uppercase"
                      onclick={() => removeBullet(i, j)}
                    >
                      ×
                    </button>
                  </div>
                {/each}
                <button
                  type="button"
                  class="self-start border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase"
                  onclick={() => addBullet(i)}
                >
                  Add bullet
                </button>
              </div>
            </div>
          {/each}
        </div>
      </section>

      <section class="border border-ink bg-surface p-4">
        <div class="mb-3 flex items-center justify-between">
          <h2 class="font-mono text-xs tracking-wide text-ink/70 uppercase">Education</h2>
          <button
            type="button"
            class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase"
            onclick={addEducation}
          >
            Add entry
          </button>
        </div>
        <div class="flex flex-col gap-3">
          {#each education as entry, i (i)}
            <div class="flex flex-wrap gap-3 border border-ink/40 bg-ground p-3">
              <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.Institution} placeholder="Institution" />
              <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.Degree} placeholder="Degree" />
              <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.Field} placeholder="Field" />
              <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.StartDate} placeholder="Start" />
              <input class="border border-ink bg-surface px-3 py-2" bind:value={entry.EndDate} placeholder="End" />
              <button
                type="button"
                class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-orange uppercase"
                onclick={() => removeEducation(i)}
              >
                Remove
              </button>
            </div>
          {/each}
        </div>
      </section>

      <div class="flex items-center gap-3">
        <button
          class="border border-ink bg-orange px-4 py-2 font-mono text-sm font-bold tracking-wide text-surface uppercase disabled:opacity-50"
          type="submit"
          disabled={saving}
        >
          Save
        </button>
        {#if saveMessage}<span class="font-mono text-xs text-ink/60 uppercase">{saveMessage}</span>{/if}
      </div>
    </form>
  {/if}
</div>
