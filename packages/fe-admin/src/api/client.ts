export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
  orgId?: string
): Promise<T> {
  const headers = new Headers(options.headers || {});
  if (!(options.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (orgId) {
    headers.set("X-Org-Id", orgId);
  }

  const res = await fetch(path, {
    ...options,
    credentials: "include",
    headers,
  });

  if (!res.ok) {
    let msg = `Request failed (${res.status})`;
    try {
      const data = await res.json();
      if (data?.error) msg = data.error;
    } catch {
      // ignore json parse failure
    }
    throw new Error(msg);
  }
  return res.json() as Promise<T>;
}
