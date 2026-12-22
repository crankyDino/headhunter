#!/usr/bin/env bun
// CLI entrypoint invoked by the Go API as a subprocess (see
// api/internal/infrastructure/render for the Go-side adapter).
// Reads a RenderDocumentInput as JSON on stdin, writes the document
// to input.outPath, prints {"ok": true} or {"ok": false, "error": "..."}
// to stdout, and exits non-zero on failure — the Go side reads the
// exit code, not just stdout, to decide success.
import { renderDocument, type RenderDocumentInput } from "./renderDocument";

async function main() {
  const chunks: Uint8Array[] = [];
  for await (const chunk of Bun.stdin.stream()) {
    chunks.push(chunk);
  }
  const raw = Buffer.concat(chunks).toString("utf-8");

  let input: RenderDocumentInput;
  try {
    input = JSON.parse(raw);
  } catch (err) {
    console.log(JSON.stringify({ ok: false, error: `invalid JSON on stdin: ${err}` }));
    process.exit(1);
  }

  try {
    await renderDocument(input);
    console.log(JSON.stringify({ ok: true }));
  } catch (err) {
    console.log(JSON.stringify({ ok: false, error: String(err) }));
    process.exit(1);
  }
}

main();
