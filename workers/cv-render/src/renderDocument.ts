import { writeFileSync } from "node:fs";
import { renderTemplate, renderHandlebarsToPDF } from "./render";

export interface RenderDocumentInput {
  templateType: "handlebars" | "plain_text";
  template: string;
  data: unknown;
  outPath: string;
}

/**
 * Renders a CV template against CV data and writes the final document
 * to outPath. handlebars templates go through HTML -> Chromium -> PDF;
 * plain_text templates (ATS-friendly) are written directly as text,
 * no Chromium involved — see the spec's two template types.
 */
export async function renderDocument(input: RenderDocumentInput): Promise<void> {
  const rendered = renderTemplate(input.template, input.data);

  switch (input.templateType) {
    case "plain_text":
      writeFileSync(input.outPath, rendered, "utf-8");
      return;
    case "handlebars":
      await renderHandlebarsToPDF(rendered, input.outPath);
      return;
    default: {
      // Exhaustiveness check: a new templateType added to the union
      // without a case here fails to compile, rather than silently
      // guessing a rendering path for it.
      const _exhaustive: never = input.templateType;
      throw new Error(`unknown template type: ${_exhaustive}`);
    }
  }
}
