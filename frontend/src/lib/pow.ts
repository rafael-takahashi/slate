import { getPowChallenge } from './api'
import PowWorker from '../workers/pow.worker.ts?worker'

export async function computePow(path: string): Promise<string> {
  const { challenge, difficulty } = await getPowChallenge()
  return new Promise((resolve, reject) => {
    const w = new PowWorker()
    w.onmessage = (e: MessageEvent<{ token: string }>) => {
      resolve(e.data.token)
      w.terminate()
    }
    w.onerror = (err) => {
      reject(err)
      w.terminate()
    }
    w.postMessage({ challenge, path, difficulty })
  })
}
