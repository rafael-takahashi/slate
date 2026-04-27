export interface SlateData {
  content: string
  version: number
}

export interface WriteOk { version: number }
export interface WriteConflict { content: string; version: number }
export type WriteResult =
  | { kind: 'ok'; version: number }
  | { kind: 'conflict'; content: string; version: number }
  | { kind: 'locked' }
  | { kind: 'rate_limited'; retryAfter?: number }
  | { kind: 'too_large' }
  | { kind: 'forbidden' }
  | { kind: 'error'; status: number; message: string }

export interface PowChallenge {
  challenge: string
  difficulty: number
}

const API = import.meta.env.VITE_API_URL ?? ''

export async function getSlate(path: string): Promise<SlateData> {
  const r = await fetch(`${API}/slate/${path}`)
  if (!r.ok) throw new Error(`GET failed: ${r.status}`)
  return r.json()
}

export async function getPowChallenge(): Promise<PowChallenge> {
  const r = await fetch(`${API}/pow/challenge`)
  if (!r.ok) throw new Error(`PoW challenge failed: ${r.status}`)
  return r.json()
}

export async function postSlate(
  path: string,
  content: string,
  baseVersion: number,
  pow: string,
): Promise<WriteResult> {
  const r = await fetch(`${API}/slate/${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ content, base_version: baseVersion, pow }),
  })
  if (r.status === 200) {
    const j = (await r.json()) as WriteOk
    return { kind: 'ok', version: j.version }
  }
  if (r.status === 409) {
    const j = (await r.json()) as WriteConflict
    return { kind: 'conflict', content: j.content, version: j.version }
  }
  if (r.status === 423) return { kind: 'locked' }
  if (r.status === 413) return { kind: 'too_large' }
  if (r.status === 403) return { kind: 'forbidden' }
  if (r.status === 429) {
    const ra = r.headers.get('Retry-After')
    return { kind: 'rate_limited', retryAfter: ra ? parseInt(ra, 10) : undefined }
  }
  return { kind: 'error', status: r.status, message: await r.text().catch(() => '') }
}

export async function postReport(
  path: string,
  category: string,
  context: string,
): Promise<boolean> {
  const r = await fetch(`${API}/report`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ path, category, context: context || undefined }),
  })
  return r.ok
}
