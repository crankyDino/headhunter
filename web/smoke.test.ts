import { expect, test } from "bun:test";

// Proves the Bun test runner works in this package. Replace once the
// Svelte app (Slice 8, dashboard) lands with real component tests.
test("bun test harness runs in web/", () => {
  expect(1 + 1).toBe(2);
});
