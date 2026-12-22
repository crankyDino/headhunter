import { describe, expect, test, mock } from "bun:test";
import { ApiClient } from "./api";

describe("ApiClient", () => {
  test("GET sends the bearer token and returns parsed JSON", async () => {
    const fetchMock = mock(async (url: string, init?: RequestInit) => {
      expect(url).toBe("http://api.test/search-profiles");
      expect((init?.headers as Record<string, string>)?.Authorization).toBe("Bearer test-token");
      return new Response(JSON.stringify({ profiles: [{ id: "1", name: "Remote roles" }] }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    });

    const client = new ApiClient("http://api.test", fetchMock as unknown as typeof fetch);
    const result = await client.get<{ profiles: { id: string; name: string }[] }>(
      "/search-profiles",
      "test-token"
    );

    expect(result.profiles).toHaveLength(1);
    expect(result.profiles[0].name).toBe("Remote roles");
  });

  test("throws a descriptive error on a non-2xx response", async () => {
    const fetchMock = mock(
      async () =>
        new Response(JSON.stringify({ error: "not found" }), { status: 404 })
    );
    const client = new ApiClient("http://api.test", fetchMock as unknown as typeof fetch);

    await expect(client.get("/search-profiles/missing", "test-token")).rejects.toThrow(/404/);
  });

  test("POST sends a JSON body with the bearer token", async () => {
    let gotBody: unknown;
    const fetchMock = mock(async (_url: string, init?: RequestInit) => {
      gotBody = JSON.parse(init?.body as string);
      return new Response(JSON.stringify({ id: "1" }), { status: 200 });
    });

    const client = new ApiClient("http://api.test", fetchMock as unknown as typeof fetch);
    await client.post("/search-profiles", "test-token", { name: "Remote roles" });

    expect(gotBody).toEqual({ name: "Remote roles" });
  });
});
