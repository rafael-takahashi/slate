import { useEffect, useRef, useState } from 'react'
import { GearIcon } from './icons'

interface Props {
  dark: boolean
  setDark: (v: boolean) => void
  sourceView: boolean
  setSourceView: (v: boolean) => void
}

export default function SettingsPopover({ dark, setDark, sourceView, setSourceView }: Props) {
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const onClick = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false)
    }
    document.addEventListener('mousedown', onClick)
    return () => document.removeEventListener('mousedown', onClick)
  }, [open])

  return (
    <div className="popover-wrap" ref={ref}>
      <button className="icon" aria-label="Settings" onClick={() => setOpen((o) => !o)}>
        <GearIcon />
      </button>
      {open && (
        <div className="popover">
          <div className="row">
            <span>Dark Mode</span>
            <div className={`switch ${dark ? 'on' : ''}`} onClick={() => setDark(!dark)} role="switch" aria-checked={dark} />
          </div>
          <div className="row">
            <span>Source View</span>
            <div className={`switch ${sourceView ? 'on' : ''}`} onClick={() => setSourceView(!sourceView)} role="switch" aria-checked={sourceView} />
          </div>
        </div>
      )}
    </div>
  )
}
