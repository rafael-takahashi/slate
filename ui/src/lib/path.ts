export const PATH_RE = /^[a-zA-Z0-9/_-]{1,100}$/

export function normalizePath(raw: string): string {
  return raw.replace(/^\/+|\/+$/g, '')
}

export function isValidPath(p: string): boolean {
  if (!p) return false
  if (p.includes('//')) return false
  return PATH_RE.test(p)
}
