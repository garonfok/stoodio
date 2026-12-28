// The dev server forwards /api to the Go API. See vite.config.ts
const BASE_URL = '/api'

async function request(method: string, path: string, body?: unknown) {
  const response = await fetch(BASE_URL + path, {
    method,
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!response.ok) {
    // The API sends errors as plain text that's fine to show
    const message = response.headers.get('Content-Type')?.startsWith('text/plain')
      ? (await response.text()).trim()
      : ''
    throw new Error(message || `${method} ${path} failed with status ${response.status}`)
  }
  return response
}

export async function getJson<T>(
  path: string,
  query: Record<string, string> = {},
): Promise<T> {
  const params = new URLSearchParams(query)
  const response = await request('GET', `${path}${params.size ? `?${params}` : ''}`)
  return response.json() as Promise<T>
}

/** For requests that change something and return it. */
export async function sendJson<T>(
  method: 'POST' | 'PUT' | 'PATCH',
  path: string,
  body?: unknown,
): Promise<T> {
  const response = await request(method, path, body)
  return response.json() as Promise<T>
}

/** For requests that change something and return nothing. */
export async function send(
  method: 'POST' | 'PUT' | 'DELETE',
  path: string,
  body?: unknown,
): Promise<void> {
  await request(method, path, body)
}
