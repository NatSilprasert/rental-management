// Custom fetch used by every Orval-generated hook/fetcher.
//
// In the browser, requests go to the same origin (`/api/...`) and Next.js
// rewrites them to the Go backend, so the httpOnly session cookie is sent
// automatically. On the server (RSC / route handlers) we call the backend
// directly and forward the incoming request's cookies.

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields?: { field: string; rule: string }[],
    public requestId?: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

const isServer = typeof window === "undefined";

async function serverInit(init: RequestInit): Promise<RequestInit> {
  const { cookies } = await import("next/headers");
  const cookieHeader = (await cookies()).toString();
  const headers = new Headers(init.headers);
  if (cookieHeader) headers.set("cookie", cookieHeader);
  return { ...init, headers, cache: "no-store" };
}

export async function apiFetch<T>(url: string, init: RequestInit = {}): Promise<T> {
  const base = isServer ? (process.env.API_URL ?? "http://localhost:8080") : "";
  const finalInit = isServer ? await serverInit(init) : { ...init, credentials: "same-origin" as const };

  const res = await fetch(`${base}${url}`, finalInit);
  const text = res.status === 204 ? "" : await res.text();
  const body = text ? JSON.parse(text) : undefined;

  if (!res.ok) {
    const err = body?.error ?? {};
    throw new ApiError(res.status, err.code ?? "unknown", err.message ?? res.statusText, err.fields, err.requestId);
  }

  // Orval's fetch client expects { data, status, headers }.
  return { data: body, status: res.status, headers: res.headers } as T;
}
