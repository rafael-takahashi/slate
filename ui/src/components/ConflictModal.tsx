interface Props {
  onDiscard: () => void
  onOverwrite: () => void
  busy: boolean
}

export default function ConflictModal({ onDiscard, onOverwrite, busy }: Props) {
  return (
    <div className="modal-backdrop">
      <div className="modal" onClick={(e) => e.stopPropagation()} style={{ maxWidth: 317 }}>
        <h2>Conflict Detected</h2>
        <p>This slate was changed while you were typing.</p>
        <div className="actions">
          <button className="primary" onClick={onDiscard} disabled={busy}>
            Discard my changes
          </button>
          <button className="danger" onClick={onOverwrite} disabled={busy}>
            {busy ? 'Overwriting…' : 'Overwrite'}
          </button>
        </div>
      </div>
    </div>
  )
}
