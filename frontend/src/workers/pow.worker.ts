/// <reference lib="webworker" />

interface PowJob {
  challenge: string
  path: string
  difficulty: number
}

async function sha256(s: string): Promise<Uint8Array> {
  const buf = new TextEncoder().encode(s)
  const hash = await crypto.subtle.digest('SHA-256', buf)
  return new Uint8Array(hash)
}

function leadingZeroBits(bytes: Uint8Array): number {
  let bits = 0
  for (let i = 0; i < bytes.length; i++) {
    const b = bytes[i]
    if (b === 0) { bits += 8; continue }
    for (let j = 7; j >= 0; j--) {
      if ((b >> j) & 1) return bits
      bits++
    }
    return bits
  }
  return bits
}

self.onmessage = async (e: MessageEvent<PowJob>) => {
  const { challenge, path, difficulty } = e.data
  let nonce = Math.floor(Math.random() * 2 ** 32)
  for (;;) {
    const h = await sha256(challenge + path + nonce)
    if (leadingZeroBits(h) >= difficulty) {
      ;(self as unknown as Worker).postMessage({ token: `${challenge}:${nonce}` })
      return
    }
    nonce++
  }
}
