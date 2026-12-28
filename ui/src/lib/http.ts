// The dev server forwards /api to the Go API. See vite.config.ts
const BASE_URL = '/api'

export async function getJson<T>(
  path: string,
  query: Record<string, string> = {},
): Promise<T> {
  const params = new URLSearchParams(query)
  const url = `${BASE_URL}${path}${params.size ? `?${params}` : ''}`

  const response = await fetch(url)
  if (!response.ok) {
    throw new Error(`GET ${path} failed with status ${response.status}`)
  }
  return response.json() as Promise<T>
}
