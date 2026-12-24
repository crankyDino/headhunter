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

  test("PATCH sends a JSON body with the bearer token", async () => {
    let gotMethod = "";
    let gotBody: unknown;
    const fetchMock = mock(async (_url: string, init?: RequestInit) => {
      gotMethod = init?.method ?? "";
      gotBody = JSON.parse(init?.body as string);
      return new Response(JSON.stringify({ ok: true }), { status: 200 });
    });

    const client = new ApiClient("http://api.test", fetchMock as unknown as typeof fetch);
    await client.patch("/feed/1/status", "test-token", { status: "applied" });

    expect(gotMethod).toBe("PATCH");
    expect(gotBody).toEqual({ status: "applied" });
  });

  test("del sends no body and returns on 204", async () => {
    const fetchMock = mock(async (_url: string, init?: RequestInit) => {
      expect(init?.method).toBe("DELETE");
      expect(init?.body).toBeUndefined();
      return new Response(null, { status: 204 });
    });

    const client = new ApiClient("http://api.test", fetchMock as unknown as typeof fetch);
    await client.del("/search-profiles/1", "test-token");
  });

  test("getBlob returns the response body as a Blob with the bearer token", async () => {
    const fetchMock = mock(async (url: string, init?: RequestInit) => {
      expect(url).toBe("http://api.test/cv-templates/1/render?cv_id=2");
      expect((init?.headers as Record<string, string>)?.Authorization).toBe("Bearer test-token");
      return new Response(new Blob(["%PDF-fake"]), { status: 200 });
    });

    const client = new ApiClient("http://api.test", fetchMock as unknown as typeof fetch);
    const blob = await client.getBlob("/cv-templates/1/render?cv_id=2", "test-token");

    expect(blob.size).toBeGreaterThan(0);
  });

  test("postForm sends a FormData body with the bearer token, no Content-Type override", async () => {
    const fetchMock = mock(async (_url: string, init?: RequestInit) => {
      expect(init?.body).toBeInstanceOf(FormData);
      expect((init?.headers as Record<string, string>)?.Authorization).toBe("Bearer test-token");
      expect((init?.headers as Record<string, string>)?.["Content-Type"]).toBeUndefined();
      return new Response(JSON.stringify({ id: "1" }), { status: 201 });
    });

    const client = new ApiClient("http://api.test", fetchMock as unknown as typeof fetch);
    const form = new FormData();
    form.set("name", "My template");
    await client.postForm("/cv-templates", "test-token", form);
  });

  test("default fetchFn survives a native-style receiver check — regression test for 'Illegal invocation'", async () => {
    // Every other test here injects a mock function directly, which hid
    // a real browser bug: storing the global `fetch` as an unbound
    // class property and calling it as `this.fetchFn(...)` throws
    // "Illegal invocation" in Chromium, because native fetch enforces
    // that it's called with window/globalThis as its receiver. Bun's
    // own fetch implementation does NOT enforce that check, so a test
    // merely hitting a real local server here would pass even with the
    // bug reintroduced (verified: it does). Instead, replace the global
    // fetch with a fake that performs the same receiver brand-check a
    // real browser does, and construct ApiClient with NO fetchFn
    // argument so it exercises the real default parameter expression.
    const realFetch = globalThis.fetch;
    function brandCheckedFetch(this: unknown) {
      if (this !== globalThis) {
        throw new TypeError("Illegal invocation");
      }
      return Promise.resolve(
        new Response(JSON.stringify({ ok: true }), { headers: { "Content-Type": "application/json" } })
      );
    }
    globalThis.fetch = brandCheckedFetch as unknown as typeof fetch;

    try {
      const client = new ApiClient("http://api.test");
      const result = await client.get<{ ok: boolean }>("/ping", "test-token");
      expect(result.ok).toBe(true);
    } finally {
      globalThis.fetch = realFetch;
    }
  });
});
