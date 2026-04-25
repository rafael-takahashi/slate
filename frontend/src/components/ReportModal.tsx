import { useState } from 'react'
import { postReport } from '../lib/api'

interface Props {
  path: string
  onClose: () => void
  onDone: (msg: string) => void
}

const CATEGORIES = [
  { v: 'spam', l: 'Spam' },
  { v: 'illegal', l: 'Illegal content' },
  { v: 'harassment', l: 'Harassment' },
  { v: 'csam', l: 'CSAM / child safety' },
  { v: 'malware', l: 'Malware / phishing' },
  { v: 'other', l: 'Other' },
]

export default function ReportModal({ path, onClose, onDone }: Props) {
  const [category, setCategory] = useState('')
  const [context, setContext] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const submit = async () => {
    if (!category) return
    setSubmitting(true)
    const ok = await postReport(path, category, context)
    setSubmitting(false)
    if (ok) {
      onDone('Report received. Thank you.')
      onClose()
    } else {
      onDone('Failed to submit report.')
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h2>Report this page</h2>
        <p>This page may contain abusive content. Submit a report and a moderator will review it.</p>
        <div className="field">
          <label>Category *</label>
          <select value={category} onChange={(e) => setCategory(e.target.value)} required>
            <option value="">Choose…</option>
            {CATEGORIES.map((c) => (
              <option key={c.v} value={c.v}>{c.l}</option>
            ))}
          </select>
        </div>
        <div className="field">
          <label>Context (optional)</label>
          <textarea
            maxLength={500}
            value={context}
            onChange={(e) => setContext(e.target.value)}
            placeholder="Anything else we should know?"
          />
        </div>
        <div className="actions">
          <button onClick={onClose}>Cancel</button>
          <button className="primary" disabled={!category || submitting} onClick={submit}>
            {submitting ? 'Submitting…' : 'Submit'}
          </button>
        </div>
      </div>
    </div>
  )
}
