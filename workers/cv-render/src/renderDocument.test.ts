import { describe, expect, test } from "bun:test";
import { renderDocument } from "./renderDocument";
import { existsSync, readFileSync, unlinkSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

describe("renderDocument", () => {
  test("plain_text: writes rendered text directly, no PDF/Chromium involved", async () => {
    const outPath = join(tmpdir(), `cv-render-plain-${Date.now()}.txt`);
    try {
      await renderDocument({
        templateType: "plain_text",
        template: "{{name}}\n\n{{summary}}",
        data: { name: "Ashley Example", summary: "Backend engineer." },
        outPath,
      });

      expect(existsSync(outPath)).toBe(true);
      const content = readFileSync(outPath, "utf-8");
      expect(content).toContain("Ashley Example");
      expect(content).toContain("Backend engineer.");
      // Must not be a PDF — plain_text is explicitly the no-Chromium path.
      expect(content.startsWith("%PDF")).toBe(false);
    } finally {
      if (existsSync(outPath)) unlinkSync(outPath);
    }
  });

  test("handlebars: renders to HTML then converts to a real PDF via Chromium", async () => {
    const outPath = join(tmpdir(), `cv-render-hbs-${Date.now()}.pdf`);
    try {
      await renderDocument({
        templateType: "handlebars",
        template: "<html><body><h1>{{name}}</h1></body></html>",
        data: { name: "Ashley Example" },
        outPath,
      });

      expect(existsSync(outPath)).toBe(true);
      const bytes = readFileSync(outPath);
      expect(bytes.subarray(0, 4).toString("ascii")).toBe("%PDF");
    } finally {
      if (existsSync(outPath)) unlinkSync(outPath);
    }
  });

  test("rejects an unknown template type rather than guessing a rendering path", async () => {
    await expect(
      renderDocument({
        // @ts-expect-error — deliberately invalid for this test
        templateType: "docx",
        template: "x",
        data: {},
        outPath: join(tmpdir(), "should-not-be-created.txt"),
      })
    ).rejects.toThrow();
  });
});
