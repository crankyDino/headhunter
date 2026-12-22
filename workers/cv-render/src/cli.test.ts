import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync, unlinkSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

function runCLIRaw(stdinText: string): Promise<{ stdout: string; exitCode: number }> {
  return new Promise((resolve, reject) => {
    const proc = Bun.spawn(["bun", "run", join(import.meta.dir, "cli.ts")], {
      stdin: "pipe",
      stdout: "pipe",
      stderr: "pipe",
    });
    proc.stdin.write(stdinText);
    proc.stdin.end();

    (async () => {
      const stdout = await new Response(proc.stdout).text();
      const exitCode = await proc.exited;
      resolve({ stdout: stdout.trim(), exitCode });
    })().catch(reject);
  });
}

function runCLI(input: unknown): Promise<{ stdout: string; exitCode: number }> {
  return runCLIRaw(JSON.stringify(input));
}

describe("cli", () => {
  test("renders a plain_text document and reports ok via the real subprocess contract", async () => {
    const outPath = join(tmpdir(), `cv-render-cli-${Date.now()}.txt`);
    try {
      const { stdout, exitCode } = await runCLI({
        templateType: "plain_text",
        template: "{{name}}",
        data: { name: "Ashley Example" },
        outPath,
      });

      expect(exitCode).toBe(0);
      expect(JSON.parse(stdout)).toEqual({ ok: true });
      expect(existsSync(outPath)).toBe(true);
      expect(readFileSync(outPath, "utf-8")).toContain("Ashley Example");
    } finally {
      if (existsSync(outPath)) unlinkSync(outPath);
    }
  });

  test("reports failure with a non-zero exit code for an unknown template type", async () => {
    const { stdout, exitCode } = await runCLI({
      templateType: "docx",
      template: "x",
      data: {},
      outPath: join(tmpdir(), "should-not-exist.txt"),
    });

    expect(exitCode).not.toBe(0);
    const body = JSON.parse(stdout);
    expect(body.ok).toBe(false);
    expect(typeof body.error).toBe("string");
  });

  test("reports failure for invalid JSON on stdin instead of crashing silently", async () => {
    const { stdout, exitCode } = await runCLIRaw("not json at all, intentionally malformed {{{");

    expect(exitCode).not.toBe(0);
    const body = JSON.parse(stdout);
    expect(body.ok).toBe(false);
  });
});
