<div class="bg-grain relative min-h-screen bg-ground">
  <main class="relative z-10 mx-auto max-w-2xl px-4 py-12">
    <p class="font-mono text-xs tracking-wide text-ink/60 uppercase">Headhunter</p>
    <h1 class="mt-1 mb-6 text-3xl font-extrabold tracking-tight">Terms of use</h1>

    <div class="flex flex-col gap-4 text-sm leading-relaxed text-ink/90">
      <p>
        Headhunter is a personal, self-hosted tool. It isn't a product or a commercial service —
        there's no public signup, and it's only used by the person who runs it and a small number
        of people they've personally invited.
      </p>

      <h2 class="mt-2 font-mono text-xs tracking-wide text-ink/70 uppercase">How your data is used</h2>
      <p>
        Your CV content, search profiles, and job-listing matches are stored in a managed Postgres
        database (Supabase) used only by this app. Scoring and CV tailoring send relevant parts of
        your CV and a job listing's text to an LLM to generate a fit score and suggested edits.
        Contact details and sensitive personal information (ID number, race/EE status, health,
        religion, criminal record) are stripped out before anything is sent to the LLM.
      </p>

      <h2 class="mt-2 font-mono text-xs tracking-wide text-ink/70 uppercase">The LLM provider note</h2>
      <p>
        The LLM used for scoring and tailoring runs on a Claude <em>subscription</em> via
        Anthropic's Agent SDK — not a commercial API plan backed by a formal Data Processing
        Agreement (DPA). For a product serving the public that would be a real gap; for a personal
        tool used by people who've been told this directly, it's a disclosure, not a guarantee.
        If that matters to you, say so before using it.
      </p>

      <h2 class="mt-2 font-mono text-xs tracking-wide text-ink/70 uppercase">Your data, your control</h2>
      <p>
        You can export everything stored about you, pause all processing, or permanently delete
        your account and every row associated with it, at any time, from Settings. Deletion is a
        hard delete — nothing is kept "for records."
      </p>

      <h2 class="mt-2 font-mono text-xs tracking-wide text-ink/70 uppercase">No warranty</h2>
      <p>
        This is run on a best-effort basis by one person. No uptime guarantee, no support SLA, no
        warranty of any kind. Use it because it's useful, not because it's a service you're owed.
      </p>
    </div>

    <a href="/" class="mt-10 inline-block font-mono text-xs tracking-wide text-ink/70 uppercase underline">
      ← Back
    </a>
  </main>
</div>
