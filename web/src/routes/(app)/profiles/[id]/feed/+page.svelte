<script lang="ts">
  import { page } from "$app/state";
  import { auth } from "#lib/auth.svelte";
  import { ApiClient } from "#lib/api";
  import { PUBLIC_API_URL } from "$app/env/public";

  interface Listing {
    ID: string;
    Source: string;
    Title: string;
    Company: string;
    Location: string;
    RemoteType: string;
    SalaryMin?: number | null;
    SalaryMax?: number | null;
    ClosingDate?: string | null;
    PostedAt?: string | null;
    URL: string;
  }
  interface FeedItem {
    FeedEntryID: string;
    Listing: Listing;
    SalaryFlagged: boolean;
    Status: "new" | "tailored" | "applied";
  }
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
  interface Score {
    FitScore: number;
    KeywordGaps: string[];
    SuggestedEdits: string[];
  }
  interface Job {
    id: string;
    type: string;
    status: "pending" | "running" | "done" | "failed";
    result?: unknown;
    error?: string;
  }
  interface TailoredExperience {
    Employer: string;
    Title: string;
    StartDate: string;
    EndDate: string;
    Bullets: string[];
  }
  interface TailoredCV {
    Summary: string;
    Skills: string[];
    Experience: TailoredExperience[];
  }

  const profileId = page.params.id;
  const api = new ApiClient(PUBLIC_API_URL);
  const statusOptions: FeedItem["Status"][] = ["new", "tailored", "applied"];

  let items: FeedItem[] = $state([]);
  let cvs: CV[] = $state([]);
  let templates: CVTemplate[] = $state([]);
  let loading = $state(true);
  let loadError = $state("");
  let scores: Record<string, Score | "loading" | "error"> = $state({});
  let tailored: Record<string, TailoredCV | "loading" | "error"> = $state({});

  function defaultCV(): CV | undefined {
    return cvs.find((c) => c.IsMaster) ?? cvs[0];
  }
  function defaultTemplate(): CVTemplate | undefined {
    return templates[0];
  }

  async function load() {
    if (!auth.session) return;
    loading = true;
    try {
      const [feedResult, cvResult, templateResult] = await Promise.all([
        api.get<{ items: FeedItem[] }>(`/search-profiles/${profileId}/feed`, auth.session.access_token),
        api.get<{ cvs: CV[] }>("/cvs", auth.session.access_token),
        api.get<{ templates: CVTemplate[] }>("/cv-templates", auth.session.access_token),
      ]);
      items = feedResult.items ?? [];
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

  async function setStatus(item: FeedItem, status: FeedItem["Status"]) {
    if (!auth.session) return;
    try {
      await api.patch(`/feed/${item.FeedEntryID}/status`, auth.session.access_token, { status });
      item.Status = status;
    } catch (err) {
      loadError = err instanceof Error ? err.message : String(err);
    }
  }

  function sleep(ms: number) {
    return new Promise((resolve) => setTimeout(resolve, ms));
  }

  // Scoring/tailoring are async: POST enqueues a job and returns
  // immediately (202 + job_id) instead of blocking on the live LLM
  // call — this polls GET /jobs/{id} until the worker (cmd/worker)
  // finishes it, so the UI never hangs waiting on the agent.
  async function pollJob(jobId: string): Promise<unknown> {
    if (!auth.session) throw new Error("not authenticated");
    for (let attempt = 0; attempt < 60; attempt++) {
      const job = await api.get<Job>(`/jobs/${jobId}`, auth.session.access_token);
      if (job.status === "done") return job.result;
      if (job.status === "failed") throw new Error(job.error || "job failed");
      await sleep(1000);
    }
    throw new Error("timed out waiting for job to complete");
  }

  async function scoreListing(item: FeedItem) {
    if (!auth.session) return;
    const cv = defaultCV();
    if (!cv) return;
    scores[item.Listing.ID] = "loading";
    try {
      const enqueued = await api.post<{ job_id: string }>(
        `/cvs/${cv.ID}/listings/${item.Listing.ID}/score`,
        auth.session.access_token,
        {}
      );
      scores[item.Listing.ID] = (await pollJob(enqueued.job_id)) as Score;
    } catch {
      scores[item.Listing.ID] = "error";
    }
  }

  async function tailorCV(item: FeedItem) {
    if (!auth.session) return;
    const cv = defaultCV();
    if (!cv) return;
    tailored[item.Listing.ID] = "loading";
    try {
      const enqueued = await api.post<{ job_id: string }>(
        `/cvs/${cv.ID}/listings/${item.Listing.ID}/tailor`,
        auth.session.access_token,
        {}
      );
      tailored[item.Listing.ID] = (await pollJob(enqueued.job_id)) as TailoredCV;
      if (item.Status === "new") await setStatus(item, "tailored");
    } catch {
      tailored[item.Listing.ID] = "error";
    }
  }
  function tailoredOf(item: FeedItem): TailoredCV | undefined {
    const t = tailored[item.Listing.ID];
    return typeof t === "object" ? t : undefined;
  }

  async function downloadCV(item: FeedItem) {
    if (!auth.session) return;
    const cv = defaultCV();
    const template = defaultTemplate();
    if (!cv || !template) return;
    const blob = await api.getBlob(
      `/cv-templates/${template.id}/render?cv_id=${cv.ID}`,
      auth.session.access_token
    );
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `cv-${item.Listing.Company}`;
    a.click();
    URL.revokeObjectURL(url);
  }

  function postingAge(postedAt?: string | null): string {
    if (!postedAt || postedAt.startsWith("0001-01-01")) return "unknown age";
    const days = Math.floor((Date.now() - new Date(postedAt).getTime()) / 86400000);
    if (days <= 0) return "today";
    return `${days}d ago`;
  }
  function salaryLabel(min?: number | null, max?: number | null): string {
    if (!min && !max) return "Not stated";
    if (min && max) return `R${min.toLocaleString()}–R${max.toLocaleString()}`;
    return `R${(min ?? max)!.toLocaleString()}`;
  }
  function scoreOf(item: FeedItem): Score | undefined {
    const s = scores[item.Listing.ID];
    return typeof s === "object" ? s : undefined;
  }
  function statusColor(status: FeedItem["Status"]): string {
    if (status === "applied") return "bg-green text-surface";
    if (status === "tailored") return "bg-blue text-surface";
    return "bg-orange text-surface";
  }
</script>

<div>
  <div class="mb-8 border-b border-ink pb-4">
    <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">Headhunter / Feed</p>
    <h1 class="mt-1 text-3xl font-extrabold tracking-tight">Listings</h1>
  </div>

  {#if loading}
    <p class="font-mono text-sm text-ink/60 uppercase">Loading…</p>
  {:else if loadError}
    <p class="border border-ink bg-orange px-3 py-2 font-mono text-sm text-surface">{loadError}</p>
  {:else if items.length === 0}
    <p class="font-mono text-sm text-ink/60 uppercase">No listings match this profile yet.</p>
  {:else}
    <ul class="flex flex-col gap-4">
      {#each items as item (item.FeedEntryID)}
        <li class="border border-ink bg-surface p-4">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <p class="text-lg font-bold tracking-tight">{item.Listing.Title}</p>
              <p class="font-mono text-xs tracking-wide text-ink/70 uppercase">
                {item.Listing.Company} · {item.Listing.Location || "Location unknown"} · {item.Listing.RemoteType}
              </p>
            </div>
            <span class="border border-ink px-2 py-1 font-mono text-xs tracking-wide uppercase {statusColor(item.Status)}">
              {item.Status}
            </span>
          </div>

          <div class="mt-3 flex flex-wrap gap-4 font-mono text-xs tracking-wide text-ink/80 uppercase">
            <span>
              {salaryLabel(item.Listing.SalaryMin, item.Listing.SalaryMax)}
              {#if item.SalaryFlagged}<span class="text-orange">⚑ flagged</span>{/if}
            </span>
            <span>{postingAge(item.Listing.PostedAt)}</span>
            <span>Source: {item.Listing.Source}</span>
            {#if item.Listing.ClosingDate}<span>Closes {item.Listing.ClosingDate}</span>{/if}
          </div>

          <div class="mt-4 flex flex-wrap items-center gap-2">
            <a
              href={item.Listing.URL}
              target="_blank"
              rel="noreferrer"
              class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase"
            >
              Apply ↗
            </a>
            <button
              class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase disabled:opacity-40"
              onclick={() => scoreListing(item)}
              disabled={!defaultCV()}
            >
              Score fit
            </button>
            <button
              class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase disabled:opacity-40"
              onclick={() => tailorCV(item)}
              disabled={!defaultCV()}
            >
              Tailor CV
            </button>
            <button
              class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink uppercase disabled:opacity-40"
              onclick={() => downloadCV(item)}
              disabled={!defaultCV() || !defaultTemplate()}
            >
              Download CV
            </button>
            {#each statusOptions as s (s)}
              {#if s !== item.Status}
                <button
                  class="border border-ink bg-surface px-3 py-1 font-mono text-xs tracking-wide text-ink/70 uppercase"
                  onclick={() => setStatus(item, s)}
                >
                  Mark {s}
                </button>
              {/if}
            {/each}
          </div>

          {#if scores[item.Listing.ID] === "loading"}
            <p class="mt-3 font-mono text-xs text-ink/60 uppercase">Scoring…</p>
          {:else if scores[item.Listing.ID] === "error"}
            <p class="mt-3 font-mono text-xs text-orange uppercase">Scoring failed</p>
          {:else if scoreOf(item)}
            <div class="mt-3 border border-ink bg-ground p-3">
              <p class="font-mono text-xs tracking-wide uppercase">Fit score: {scoreOf(item)?.FitScore}/100</p>
              {#if scoreOf(item)?.KeywordGaps.length}
                <p class="mt-2 text-sm font-bold">Gaps</p>
                <ul class="list-inside list-disc text-sm">
                  {#each scoreOf(item)?.KeywordGaps ?? [] as gap (gap)}<li>{gap}</li>{/each}
                </ul>
              {/if}
              {#if scoreOf(item)?.SuggestedEdits.length}
                <p class="mt-2 text-sm font-bold">Suggested edits</p>
                <ul class="list-inside list-disc text-sm">
                  {#each scoreOf(item)?.SuggestedEdits ?? [] as edit (edit)}<li>{edit}</li>{/each}
                </ul>
              {/if}
            </div>
          {/if}

          {#if tailored[item.Listing.ID] === "loading"}
            <p class="mt-3 font-mono text-xs text-ink/60 uppercase">Tailoring…</p>
          {:else if tailored[item.Listing.ID] === "error"}
            <p class="mt-3 font-mono text-xs text-orange uppercase">Tailoring failed</p>
          {:else if tailoredOf(item)}
            <div class="mt-3 border border-ink bg-ground p-3">
              <p class="font-mono text-xs tracking-wide uppercase">Tailored preview — reordered/reworded only, nothing invented</p>
              <p class="mt-2 text-sm">{tailoredOf(item)?.Summary}</p>
              {#if tailoredOf(item)?.Skills.length}
                <p class="mt-2 text-sm font-bold">Skills</p>
                <p class="text-sm">{(tailoredOf(item)?.Skills ?? []).join(", ")}</p>
              {/if}
              {#if tailoredOf(item)?.Experience.length}
                <p class="mt-2 text-sm font-bold">Experience</p>
                <ul class="flex flex-col gap-2 text-sm">
                  {#each tailoredOf(item)?.Experience ?? [] as exp (exp.Employer + exp.Title)}
                    <li>
                      <p class="font-bold">{exp.Title} · {exp.Employer}</p>
                      <ul class="list-inside list-disc">
                        {#each exp.Bullets as bullet (bullet)}<li>{bullet}</li>{/each}
                      </ul>
                    </li>
                  {/each}
                </ul>
              {/if}
            </div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>
