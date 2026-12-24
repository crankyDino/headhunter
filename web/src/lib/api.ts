/**
 * Thin typed wrapper around the Go API — always attaches the
 * Supabase session's access_token as a Bearer token, since every
 * real endpoint on the Go side requires it (see api/AGENTS.md rule 3
 * / the Go API's RequireAuth middleware).
 */
export class ApiClient {
  constructor(
    private readonly baseURL: string,
    // Native fetch requires being called with window/globalThis as its
    // receiver in some engines — storing the bare function reference on
    // `this` and calling it as `this.fetchFn(...)` detaches that binding
    // and throws "Illegal invocation". Bind it explicitly so this class
    // can store fetch as a property at all.
    private readonly fetchFn: typeof fetch = fetch.bind(globalThis)
  ) {}

  async get<T>(path: string, token: string): Promise<T> {
    return this.request<T>("GET", path, token);
  }

  async post<T>(path: string, token: string, body: unknown): Promise<T> {
    return this.request<T>("POST", path, token, body);
  }

  async patch<T>(path: string, token: string, body: unknown): Promise<T> {
    return this.request<T>("PATCH", path, token, body);
  }

  async del(path: string, token: string): Promise<void> {
    await this.request<void>("DELETE", path, token);
  }

  /** For multipart form uploads (CV template upload) — never sets its
   * own Content-Type, so the browser attaches the correct multipart
   * boundary. */
  async postForm<T>(path: string, token: string, form: FormData): Promise<T> {
    const res = await this.fetchFn(`${this.baseURL}${path}`, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
      body: form,
    });
    if (!res.ok) {
      const text = await res.text().catch(() => "");
      throw new Error(`API request failed: POST ${path} -> ${res.status} ${text}`);
    }
    return (await res.json()) as T;
  }

  /** For binary responses (rendered CV PDF/text download). */
  async getBlob(path: string, token: string): Promise<Blob> {
    const res = await this.fetchFn(`${this.baseURL}${path}`, {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (!res.ok) {
      const text = await res.text().catch(() => "");
      throw new Error(`API request failed: GET ${path} -> ${res.status} ${text}`);
    }
    return res.blob();
  }

  private async request<T>(method: string, path: string, token: string, body?: unknown): Promise<T> {
    const res = await this.fetchFn(`${this.baseURL}${path}`, {
      method,
      headers: {
        Authorization: `Bearer ${token}`,
        ...(body !== undefined ? { "Content-Type": "application/json" } : {}),
      },
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });

    if (!res.ok) {
      const text = await res.text().catch(() => "");
      throw new Error(`API request failed: ${method} ${path} -> ${res.status} ${text}`);
    }

    if (res.status === 204) {
      return undefined as T;
    }
    return (await res.json()) as T;
  }
}
