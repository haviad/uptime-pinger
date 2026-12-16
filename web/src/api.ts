export type Status = 'pending' | 'up' | 'down'

export interface Target {
  id: string
  url: string
  status: Status
  code: number
  latencyMs: number
  error?: string
  checkedAt: string | null
  checks: number
}

const isStatus = (v: unknown): v is Status => v === 'pending' || v === 'up' || v === 'down'

// Server data crosses a trust boundary, so check its shape before use.
export function parseTarget(x: unknown): Target | null {
  if (typeof x !== 'object' || x === null) return null
  const o = x as Record<string, unknown>
  if (
    typeof o.id !== 'string' ||
    typeof o.url !== 'string' ||
    !isStatus(o.status) ||
    typeof o.code !== 'number' ||
    typeof o.latencyMs !== 'number' ||
    typeof o.checks !== 'number'
  ) {
    return null
  }
  return {
    id: o.id,
    url: o.url,
    status: o.status,
    code: o.code,
    latencyMs: o.latencyMs,
    error: typeof o.error === 'string' ? o.error : undefined,
    checkedAt: typeof o.checkedAt === 'string' ? o.checkedAt : null,
    checks: o.checks,
  }
}

export function parseTargets(json: string): Target[] {
  const data: unknown = JSON.parse(json)
  return Array.isArray(data) ? data.flatMap((x) => parseTarget(x) ?? []) : []
}

export async function addTarget(url: string): Promise<void> {
  const res = await fetch('/api/targets', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url }),
  })
  if (!res.ok) throw new Error(await errorMessage(res))
}

export async function removeTarget(id: string): Promise<void> {
  const res = await fetch(`/api/targets/${encodeURIComponent(id)}`, { method: 'DELETE' })
  if (!res.ok) throw new Error(await errorMessage(res))
}

async function errorMessage(res: Response): Promise<string> {
  try {
    const body: unknown = await res.json()
    if (typeof body === 'object' && body !== null && 'error' in body && typeof body.error === 'string') {
      return body.error
    }
  } catch {
    // The body was not JSON. Fall through to the generic message.
  }
  return `The server answered ${res.status}.`
}
