import { expect, test } from "bun:test";

// Proves the Bun test runner works in this package. Replace once the
// first ingestion adapter (Slice 6) lands with real tests.
test("bun test harness runs in workers/", () => {
  expect(1 + 1).toBe(2);
});
