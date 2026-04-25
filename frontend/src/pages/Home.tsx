import { useState, useRef, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { isValidPath, normalizePath } from '../lib/path'
import { useTheme } from '../hooks/useTheme'
import SettingsPopover from '../components/SettingsPopover'
import { useLocalStorage } from '../hooks/useLocalStorage'

export default function Home() {
  const [dark, setDark] = useTheme()
  const [sourceView, setSourceView] = useLocalStorage<boolean>('slate.sourceView', true)
  const [val, setVal] = useState('')
  const [err, setErr] = useState('')
  const nav = useNavigate()
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => { inputRef.current?.focus() }, [])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey) return
      if (document.activeElement === inputRef.current) return
      if (e.key.length === 1 || e.key === 'Backspace') {
        inputRef.current?.focus()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const submit = (e: React.FormEvent) => {
    e.preventDefault()
    const p = normalizePath(val.trim())
    if (!isValidPath(p)) {
      setErr('Invalid path. Use letters, digits, /, _, - (1–100 chars).')
      return
    }
    nav(`/${p}`)
  }

  return (
    <div className="app">
      <div className="topbar">
        <div className="left" />
        <div className="center" />
        <div className="right">
          <SettingsPopover
            dark={dark} setDark={setDark}
            sourceView={sourceView} setSourceView={setSourceView}
          />
        </div>
      </div>

      <div className="home">
        <h1 className="title">Slate</h1>

        <form className="entry-line" onSubmit={submit}>
          <span className="prefix">{location.host}/</span>
          <span className="input-wrap">
            <span className="input-sizer" aria-hidden="true">{val || ' '}</span>
            <input
              ref={inputRef}
              value={val}
              onChange={(e) => { setVal(e.target.value); setErr('') }}
              spellCheck={false}
              autoComplete="off"
            />
          </span>
          <button type="submit" style={{ position: 'absolute', left: '-9999px' }} aria-hidden="true" tabIndex={-1}>Go</button>
        </form>

        <div className="hint">Type a name and press Enter</div>
        {err && <div className="err">{err}</div>}
      </div>
    </div>
  )
}
