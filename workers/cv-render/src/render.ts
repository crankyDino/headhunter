import Handlebars from "handlebars";
import { spawn } from "node:child_process";
import { mkdtempSync, writeFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

/**
 * Fills a Handlebars template with CV data. Used for both template
 * types — handlebars templates render to HTML (then PDF via
 * Chromium), plain_text templates render straight to the final text,
 * no Chromium step. Unlike the Go side's StripForLLM, this is the
 * document the user actually downloads/submits — contact details are
 * expected and never stripped here.
 */
export function renderTemplate(template: string, data: unknown): string {
  const compiled = Handlebars.compile(template, { noEscape: false, strict: false });
  return compiled(data);
}

/**
 * CHROMIUM_PATH must point at a headless-capable Chromium/Chrome
 * binary — see workers/cv-render/README.md for how this was sourced
 * on the host (already-present binary, missing system libs installed
 * separately; Chromium itself is never auto-installed by this code).
 */
function chromiumPath(): string {
  const path = process.env.CHROMIUM_PATH;
  if (!path) {
    throw new Error("CHROMIUM_PATH is not set — cannot render a PDF without a Chromium binary");
  }
  return path;
}

/**
 * Converts rendered HTML to a PDF file via headless Chromium's native
 * --print-to-pdf flag. No Puppeteer/Playwright dependency — one less
 * thing to install, and --print-to-pdf has been stable in Chrome
 * since M59.
 */
export async function renderHandlebarsToPDF(html: string, outPath: string): Promise<void> {
  const dir = mkdtempSync(join(tmpdir(), "cv-render-"));
  const htmlPath = join(dir, "input.html");
  writeFileSync(htmlPath, html, "utf-8");

  try {
    await new Promise<void>((resolve, reject) => {
      const proc = spawn(chromiumPath(), [
        "--headless",
        "--disable-gpu",
        "--no-sandbox",
        `--print-to-pdf=${outPath}`,
        htmlPath,
      ]);

      let stderr = "";
      proc.stderr?.on("data", (chunk) => {
        stderr += chunk.toString();
      });

      proc.on("error", reject);
      proc.on("exit", (code) => {
        if (code === 0) {
          resolve();
        } else {
          reject(new Error(`chromium exited with code ${code}: ${stderr}`));
        }
      });
    });
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}
