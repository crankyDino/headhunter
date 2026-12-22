/**
 * Thin typed wrapper around the Go API — always attaches the
 * Supabase session's access_token as a Bearer token, since every
 * real endpoint on the Go side requires it (see api/AGENTS.md rule 3
 * / the Go API's RequireAuth middleware).
 */
export class ApiClient {
  constructor(
    private readonly baseURL: string,
    private readonly fetchFn: typeof fetch = fetch
  ) {}

  async get<T>(path: string, token: string): Promise<T> {
    return this.request<T>("GET", path, token);
  }

  async post<T>(path: string, token: string, body: unknown): Promise<T> {
    return this.request<T>("POST", path, token, body);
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

    return (await res.json()) as T;
  }
}
