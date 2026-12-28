# API server. Also needs Bun + headless Chromium at runtime: the Go
# server shells out to workers/cv-render/src/cli.ts (via
# CV_RENDER_CLI_PATH) to render CV PDFs — see
# internal/infrastructure/render and workers/cv-render/README.md.
#
# Build from the repo root:
#   docker build -f api/Dockerfile -t headhunter-api .

FROM golang:1.25-bookworm AS go-builder
WORKDIR /src
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM oven/bun:1 AS bun-deps
WORKDIR /app
COPY workers/cv-render/package.json workers/cv-render/bun.lock ./
RUN bun install --production --frozen-lockfile
COPY workers/cv-render/src ./src

FROM debian:bookworm-slim
# Debian's own `chromium` package (unlike Ubuntu's apt chromium-browser,
# which is a snap-install stub that fails in containers — see
# .github/workflows/ci.yml history) pulls in every shared library it
# needs on its own.
RUN apt-get update && apt-get install -y --no-install-recommends \
      chromium ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=oven/bun:1 /usr/local/bin/bun /usr/local/bin/bun
COPY --from=go-builder /out/server /app/server
COPY --from=bun-deps /app /app/cv-render

ENV CHROMIUM_PATH=/usr/bin/chromium
ENV CV_RENDER_CLI_PATH=/app/cv-render/src/cli.ts

WORKDIR /app
EXPOSE 10000
# Render injects $PORT; the app itself reads API_PORT (see
# internal/infrastructure/config) — map one to the other at startup
# rather than changing the app's own env var convention.
CMD ["sh", "-c", "API_PORT=${PORT:-10000} exec /app/server"]
