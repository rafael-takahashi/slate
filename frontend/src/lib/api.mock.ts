import type { SlateData, PowChallenge, WriteResult } from './api'

const db = new Map<string, { content: string; version: number }>()

export async function getSlate(path: string): Promise<SlateData> {
  await delay(120)
  const entry = db.get(path)
  if (entry) return { ...entry }
  return { content: '', version: 0 }
}

export async function getPowChallenge(): Promise<PowChallenge> {
  await delay(30)
  return { challenge: 'mock-challenge', difficulty: 1 }
}

export async function postSlate(
  path: string,
  content: string,
  baseVersion: number,
  _pow: string,
): Promise<WriteResult> {
  await delay(200)
  const current = db.get(path)
  const serverVersion = current?.version ?? 0
  if (serverVersion !== baseVersion) {
    return { kind: 'conflict', content: current?.content ?? '', version: serverVersion }
  }
  const next = serverVersion + 1
  db.set(path, { content, version: next })
  return { kind: 'ok', version: next }
}

export async function postReport(
  _path: string,
  _category: string,
  _context: string,
): Promise<boolean> {
  await delay(80)
  return true
}

function delay(ms: number) {
  return new Promise<void>((r) => setTimeout(r, ms))
}
