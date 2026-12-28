# Frontend. PUBLIC_* vars are declared `static: true` in src/env.ts
# (SvelteKit's explicit env system) — they're inlined at build time,
# not read at runtime, so they must be passed as build ARGs, not just
# container env vars.
#
# Build from the repo root:
#   docker build -f web/Dockerfile -t headhunter-web \
#     --build-arg PUBLIC_API_URL=https://headhunter-api.onrender.com \
#     --build-arg PUBLIC_SUPABASE_URL=https://xxxx.supabase.co \
#     --build-arg PUBLIC_SUPABASE_ANON_KEY=... .

FROM oven/bun:1 AS builder
WORKDIR /app
COPY web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile
COPY web/ ./

ARG PUBLIC_API_URL
ARG PUBLIC_SUPABASE_URL
ARG PUBLIC_SUPABASE_ANON_KEY
ENV PUBLIC_API_URL=$PUBLIC_API_URL
ENV PUBLIC_SUPABASE_URL=$PUBLIC_SUPABASE_URL
ENV PUBLIC_SUPABASE_ANON_KEY=$PUBLIC_SUPABASE_ANON_KEY

# TEMPORARY debug line — remove once the "supabaseUrl is required" runtime
# error is diagnosed. Prints presence/length only, never the actual value,
# so this is safe to leave in a build log.
RUN echo "DEBUG build-arg check: PUBLIC_API_URL len=${#PUBLIC_API_URL} PUBLIC_SUPABASE_URL len=${#PUBLIC_SUPABASE_URL} PUBLIC_SUPABASE_ANON_KEY len=${#PUBLIC_SUPABASE_ANON_KEY}"

RUN bun run prepare && bun run build

FROM oven/bun:1-slim
WORKDIR /app
COPY --from=builder /app/build ./build
EXPOSE 3000
CMD ["bun", "./build/index.js"]
