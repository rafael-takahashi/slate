import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useBlocker, useLocation, useNavigate } from 'react-router-dom'
import TopBar, { type SaveState } from '../components/TopBar'
import ConflictModal from '../components/ConflictModal'
import ReportModal from '../components/ReportModal'
import { getSlate, postSlate } from '../lib/api'
import { computePow } from '../lib/pow'
import { renderMarkdown } from '../lib/markdown'
import { isValidPath, normalizePath } from '../lib/path'
import { useTheme } from '../hooks/useTheme'
import { useLocalStorage } from '../hooks/useLocalStorage'
import type { WriteResult } from '../lib/api'

const DEBOUNCE_MS = 800
const MAX_BYTES = 100 * 1024
const WARN_BYTES = MAX_BYTES * 0.9

function utf8Bytes(s: string): number {
  return new TextEncoder().encode(s).length
}

export default function SlatePage() {
  const loc = useLocation()
  const nav = useNavigate()
  const path = useMemo(() => normalizePath(decodeURIComponent(loc.pathname)), [loc.pathname])

  const [dark, setDark] = useTheme()
  const [sourceView, setSourceView] = useLocalStorage<boolean>('slate.sourceView', true)

  const [content, setContent] = useState('')
  const [saveState, setSaveState] = useState<SaveState>('saved')
  const [loadedPath, setLoadedPath] = useState<string | null>(null)
  const [fetchError, setFetchError] = useState<{ path: string; message: string } | null>(null)
  const [conflictOpen, setConflictOpen] = useState(false)
  const [conflictBusy, setConflictBusy] = useState(false)
  const [reportOpen, setReportOpen] = useState(false)
  const [toast, setToast] = useState<string | null>(null)
  const [editing, setEditing] = useState(false)
  const [locked, setLocked] = useState(false)

  const versionRef = useRef(0)
  const dirtyRef = useRef(false)
  const inFlightRef = useRef(false)
  const latestContentRef = useRef('')
  const debounceRef = useRef<number | null>(null)
  const conflictServerRef = useRef<{ content: string; version: number } | null>(null)
  const editorRef = useRef<HTMLTextAreaElement>(null)

  const showToast = (msg: string) => {
    setToast(msg)
    setTimeout(() => setToast(null), 2500)
  }

  const pathError = isValidPath(path) ? null : 'Invalid path.'
  const loaded = loadedPath === path
  const error = fetchError?.path === path ? fetchError.message : null

  // Validate path / load
  useEffect(() => {
    if (!isValidPath(path)) return
    let cancelled = false
    getSlate(path)
      .then((d) => {
        if (cancelled) return
        setContent(d.content)
        latestContentRef.current = d.content
        versionRef.current = d.version
        setLoadedPath(path)
      })
      .catch((e) => { if (!cancelled) setFetchError({ path, message: String(e) }) })
    return () => { cancelled = true }
  }, [path])

  const performWriteRef = useRef<((overrideVersion?: number) => Promise<void>) | null>(null)

  const performWrite = useCallback(async (overrideVersion?: number) => {
    if (locked) return
    if (utf8Bytes(latestContentRef.current) > MAX_BYTES) return
    inFlightRef.current = true
    setSaveState('saving')
    const body = latestContentRef.current
    const baseVersion = overrideVersion ?? versionRef.current
    let result: WriteResult
    try {
      const pow = await computePow(path)
      result = await postSlate(path, body, baseVersion, pow)
    } catch (e) {
      inFlightRef.current = false
      setSaveState('unsaved')
      showToast(`Save failed: ${String(e)}`)
      return
    }

    inFlightRef.current = false

    if (result.kind === 'ok') {
      versionRef.current = result.version
      if (latestContentRef.current !== body || dirtyRef.current) {
        dirtyRef.current = false
        // newer changes pending — fire again
        void performWriteRef.current?.()
      } else {
        setSaveState('saved')
      }
      return
    }
    if (result.kind === 'conflict') {
      conflictServerRef.current = { content: result.content, version: result.version }
      setSaveState('conflict')
      setConflictOpen(true)
      return
    }
    if (result.kind === 'locked') {
      setLocked(true)
      setSaveState('saved')
      showToast('This page has been locked.')
      return
    }
    if (result.kind === 'too_large') {
      setSaveState('unsaved')
      showToast('Content exceeds 100 KB limit.')
      return
    }
    if (result.kind === 'rate_limited') {
      setSaveState('unsaved')
      showToast(`Rate limited. Retry in ${result.retryAfter ?? '?'}s.`)
      return
    }
    if (result.kind === 'forbidden') {
      setSaveState('unsaved')
      showToast('Write rejected (PoW failed).')
      return
    }
    setSaveState('unsaved')
    showToast(`Save failed (${result.status}).`)
  }, [path, locked])

  useEffect(() => {
    performWriteRef.current = performWrite
  }, [performWrite])

  const scheduleSave = useCallback(() => {
    if (debounceRef.current !== null) clearTimeout(debounceRef.current)
    debounceRef.current = window.setTimeout(() => {
      debounceRef.current = null
      if (inFlightRef.current) {
        dirtyRef.current = true
        return
      }
      void performWrite()
    }, DEBOUNCE_MS)
  }, [performWrite])

  const onChange = (v: string) => {
    setContent(v)
    latestContentRef.current = v
    if (locked || conflictOpen) return
    if (utf8Bytes(v) > MAX_BYTES) {
      if (debounceRef.current !== null) {
        clearTimeout(debounceRef.current)
        debounceRef.current = null
      }
      setSaveState('unsaved')
      return
    }
    setSaveState('unsaved')
    scheduleSave()
  }

  // Conflict handlers
  const onDiscard = () => {
    const srv = conflictServerRef.current
    if (!srv) return
    setContent(srv.content)
    latestContentRef.current = srv.content
    versionRef.current = srv.version
    conflictServerRef.current = null
    setConflictOpen(false)
    setSaveState('saved')
    dirtyRef.current = false
  }
  const onOverwrite = async () => {
    const srv = conflictServerRef.current
    if (!srv) return
    setConflictBusy(true)
    await performWrite(srv.version)
    setConflictBusy(false)
    if (!conflictServerRef.current || conflictServerRef.current === srv) {
      // success path resets state via performWrite (saveState=saved)
      conflictServerRef.current = null
      setConflictOpen(false)
    }
  }

  // Block SPA navigation (links, nav()) when unsaved
  const blocker = useBlocker(saveState !== 'saved')

  // Block hard navigation (tab close, refresh, URL bar) when unsaved
  useEffect(() => {
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      if (saveState !== 'saved') {
        e.preventDefault()
      }
    }
    window.addEventListener('beforeunload', onBeforeUnload)
    return () => window.removeEventListener('beforeunload', onBeforeUnload)
  }, [saveState])

  const previewHtml = useMemo(() => renderMarkdown(content), [content])

  if (pathError ?? error) {
    return (
      <div className="app">
        <TopBar
          path={path}
          saveState="saved"
          dark={dark} setDark={setDark}
          sourceView={sourceView} setSourceView={setSourceView}
          onReport={() => {}}
        />
        <div style={{ padding: 24, textAlign: 'center', color: 'var(--danger)' }}>
          {pathError ?? error} <button onClick={() => nav('/')}>Home</button>
        </div>
      </div>
    )
  }

  const bytes = utf8Bytes(content)
  const limitExceeded = bytes > MAX_BYTES
  const showSizeBanner = bytes >= WARN_BYTES

  const editorReadOnly = conflictOpen || locked

  return (
    <div className="app">
      <TopBar
        path={path}
        saveState={saveState}
        dark={dark} setDark={setDark}
        sourceView={sourceView} setSourceView={setSourceView}
        onReport={() => setReportOpen(true)}
      />
      {showSizeBanner && (
        <div className="banner">
          {limitExceeded
            ? `100 KB limit exceeded (${(bytes / 1024).toFixed(1)} KB). Content will not be saved until reduced.`
            : `Approaching the 100 KB limit (${(bytes / 1024).toFixed(1)} KB).`}
        </div>
      )}
      {locked && <div className="banner">This page has been locked by an administrator.</div>}
      {!loaded ? (
        <div style={{ padding: 24, textAlign: 'center', color: 'var(--text-muted)' }}>Loading…</div>
      ) : sourceView ? (
        <div className="editor-area split">
          <div className="pane editor split-pane">
            <textarea
              ref={editorRef}
              value={content}
              onChange={(e) => onChange(e.target.value)}
              readOnly={editorReadOnly}
              placeholder="## Title&#10;Write markdown…"
              spellCheck={false}
            />
          </div>
          <div className="pane preview">
            <div className="markdown" dangerouslySetInnerHTML={{ __html: previewHtml }} />
          </div>
        </div>
      ) : (
        <div className="editor-area single">
          {editing ? (
            <div className="pane editor">
              <textarea
                ref={editorRef}
                autoFocus
                value={content}
                onChange={(e) => onChange(e.target.value)}
                onBlur={() => setEditing(false)}
                readOnly={editorReadOnly}
                placeholder="## Title&#10;Write markdown…"
                spellCheck={false}
              />
            </div>
          ) : (
            <div
              className="pane preview preview-clickable"
              onClick={() => !editorReadOnly && setEditing(true)}
            >
              <div className="markdown" dangerouslySetInnerHTML={{ __html: previewHtml || '<p style="color:var(--text-muted)">Click to edit…</p>' }} />
            </div>
          )}
        </div>
      )}

      {conflictOpen && (
        <ConflictModal onDiscard={onDiscard} onOverwrite={onOverwrite} busy={conflictBusy} />
      )}
      {reportOpen && (
        <ReportModal
          path={path}
          onClose={() => setReportOpen(false)}
          onDone={showToast}
        />
      )}
      {toast && <div className="toast">{toast}</div>}
      {blocker.state === 'blocked' && (
        <div className="modal-backdrop">
          <div className="modal">
            <p>You have unsaved changes. Leave anyway?</p>
            <div className="actions">
              <button onClick={() => blocker.reset()}>Stay</button>
              <button className="danger" onClick={() => blocker.proceed()}>Leave</button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
