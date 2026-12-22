# cv-render

Renders a filled CV template to its final document — PDF for `handlebars`
templates (via headless Chromium), plain text for `plain_text` templates
(ATS-friendly, no Chromium). See the spec's CV template section.

## Running

```
echo '{"templateType":"plain_text","template":"{{name}}","data":{"name":"Ashley"},"outPath":"/tmp/out.txt"}' \
  | CHROMIUM_PATH=/path/to/chrome bun run src/cli.ts
```

Prints `{"ok": true}` on success, `{"ok": false, "error": "..."}` on
failure, with a matching process exit code. The Go API's
`internal/infrastructure/render` package shells out to this CLI —
read that package before changing this contract.

## Chromium setup (this host)

Chromium itself was already present on this box at
`/opt/data/tools/chromium-1254/chrome-linux64/chrome` (pulled in for
an unrelated feature) but couldn't run — missing ~10 shared libraries
Debian/Ubuntu's headless Chrome needs: `libnss3`, `libnspr4`,
`libatk1.0-0`, `libatk-bridge2.0-0`, `libcups2`, `libasound2t64`,
`libcairo2`, `libpango-1.0-0`, `libxdamage1`, `libatspi2.0-0`.

```
apt-get install -y libnss3 libnspr4 libatk1.0-0 libatk-bridge2.0-0 \
  libcups2 libasound2t64 libcairo2 libpango-1.0-0 libxdamage1 libatspi2.0-0
```

`CHROMIUM_PATH` must point at a binary satisfying those libraries.
`renderHandlebarsToPDF` throws immediately if `CHROMIUM_PATH` is unset
— it never falls back to searching `PATH`.

## Why no Puppeteer/Playwright

Chrome's own `--headless --print-to-pdf` flag has been stable since
M59. No extra npm dependency needed just for PDF generation — only
`handlebars` for templating.
