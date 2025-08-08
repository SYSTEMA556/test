// src/lib/api.ts
export async function apiFetch<T>(path: string): Promise<T> {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json' }
  });
  if (!res.ok) throw new Error(`API error ${res.status}`);
  return await res.json();
}
