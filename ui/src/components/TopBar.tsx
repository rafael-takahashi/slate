import { Link } from 'react-router-dom'
import SettingsPopover from './SettingsPopover'
import { FlagIcon } from './icons'

export type SaveState = 'saved' | 'saving' | 'unsaved' | 'conflict'

interface Props {
  path: string
  saveState: SaveState
  dark: boolean
  setDark: (v: boolean) => void
  sourceView: boolean
  setSourceView: (v: boolean) => void
  onReport: () => void
}

const labels: Record<SaveState, string> = {
  saved: '✓ Saved',
  saving: 'Saving…',
  unsaved: 'Unsaved changes',
  conflict: 'Conflict',
}

export default function TopBar(p: Props) {
  return (
    <div className="topbar">
      <div className="left">
        <Link to="/" className="logo">Slate</Link>
        <span className="save-state" data-state={p.saveState}>
          {labels[p.saveState]}
        </span>
      </div>
      <div className="center">{p.path}</div>
      <div className="right">
        <button className="icon" aria-label="Report" onClick={p.onReport}>
          <FlagIcon />
        </button>
        <SettingsPopover
          dark={p.dark}
          setDark={p.setDark}
          sourceView={p.sourceView}
          setSourceView={p.setSourceView}
        />
      </div>
    </div>
  )
}
