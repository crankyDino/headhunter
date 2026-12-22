import { describe, expect, test } from "bun:test";
import { renderTemplate, renderHandlebarsToPDF } from "./render";
import { existsSync, readFileSync, unlinkSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

describe("renderTemplate", () => {
  test("fills Handlebars placeholders from CV data", () => {
    const template = "<h1>{{name}}</h1><p>{{summary}}</p>";
    const data = { name: "Ashley Example", summary: "Backend engineer." };

    const result = renderTemplate(template, data);

    expect(result).toContain("Ashley Example");
    expect(result).toContain("Backend engineer.");
  });

  test("renders a loop over experience entries", () => {
    const template = "{{#each experience}}<li>{{title}} at {{employer}}</li>{{/each}}";
    const data = {
      experience: [
        { title: "Senior Engineer", employer: "Acme Corp" },
        { title: "Engineer", employer: "Globex" },
      ],
    };

    const result = renderTemplate(template, data);

    expect(result).toContain("Senior Engineer at Acme Corp");
    expect(result).toContain("Engineer at Globex");
  });

  test("missing fields render as empty, not as literal {{placeholder}} text", () => {
    const template = "<p>{{missingField}}</p>";

    const result = renderTemplate(template, {});

    expect(result).not.toContain("{{missingField}}");
  });
});

describe("renderHandlebarsToPDF", () => {
  test("produces a real PDF file from rendered HTML", async () => {
    const html = "<html><body><h1>Test CV</h1></body></html>";
    const outPath = join(tmpdir(), `cv-render-test-${Date.now()}.pdf`);

    try {
      await renderHandlebarsToPDF(html, outPath);

      expect(existsSync(outPath)).toBe(true);
      const bytes = readFileSync(outPath);
      expect(bytes.length).toBeGreaterThan(0);
      // Real PDF magic bytes — proves Chromium actually produced a PDF,
      // not just an empty/placeholder file.
      expect(bytes.subarray(0, 4).toString("ascii")).toBe("%PDF");
    } finally {
      if (existsSync(outPath)) unlinkSync(outPath);
    }
  });
});
