# Slate — Product Requirements Document

## 1. Overview

Slate is a Dontpad-style anonymous, path-addressable text app with a markdown renderer. Users navigate to a `/path` to read or write markdown content. There is no authentication, no account system, and no page discovery — paths are accessed by direct URL or by typing into a path input on the homepage.

### Core value proposition

Zero-friction markdown notepad. Open a URL, write markdown, share the URL.

### Out of scope for v1

- Authentication, accounts, user identity
- Page discovery, search, indexing, listings
- Page expiration (pages persist indefinitely until removed via abuse process)
- Mobile / responsive layouts (desktop only)
- Real-time collaborative editing (CRDT/OT)
- Diff view in conflict dialog
- Syntax highlighting in code blocks (nice-to-have, not required)
- Read-only share URLs
- Raw markdown endpoints (e.g., `/path.md`)

---

## 2. User-facing features

### 2.1 Homepage (`/`)

- A single text input where users type a path and submit to navigate to `/{path}`.
- Brief explainer text describing what Slate is.
- No listing of existing pages.

### 2.2 Page view (`/{path}`)

A page consists of a markdown source pane and a rendered preview pane, plus a top bar.

#### Top bar

- Centered: the current path (e.g., `UX/UI`).
- Right side: a settings gear icon, and a separate report icon (see 2.6).

#### View modes

The user can switch between two view modes via the Source View toggle in settings (see 2.5). Mode preference is stored in `localStorage` (per-user, not per-page).

**Source View ON ("Edit mode" / side-by-side):**

- Two panes side by side.
- Left pane: raw markdown source (editable textarea).
- Right pane: rendered markdown preview (read-only).
- Both panes scroll independently.

**Source View OFF ("Obsidian-like mode"):**

- Single pane.
- While the user is actively editing (focus in the editor), shows raw markdown.
- When the editor loses focus, shows the rendered preview.
- Clicking the preview returns focus to the editor and shows raw markdown again.

### 2.3 Editing & saving

- Edits are saved via debounced autosave triggered on keystroke (typing or backspacing). Debounce window: **800 ms** of inactivity before POSTing.
- The client must never have more than one write in flight per path. If a write is in flight when the debounce fires, set a `dirty` flag. When the response returns (success or conflict), if `dirty` is true, immediately fire another write with the latest content and the latest known `version`.
- Visual save state indicator (subtle, e.g., a small dot or text near the path):
  - "Saved" — last write succeeded
  - "Saving..." — write in flight
  - "Unsaved changes" — dirty, debounce pending
  - "Conflict" — a 409 occurred and the dialog is open

### 2.4 Conflict handling

When the server returns `409 Conflict` on a write (see 3.3), the client:

1. Immediately freezes the editor (read-only) and opens a modal dialog.
2. The modal contains:
   - Title: "Conflict Detected"
   - Body: "This slate was changed while you were typing."
   - Two buttons: **Discard my changes** (primary/neutral) and **Overwrite** (destructive/red).
3. **Discard my changes** → replace editor content with the server's current content (returned in the 409 body), update the held `version`, close the modal, unfreeze the editor.
4. **Overwrite** → re-send the write with `base_version` set to the new `version` returned in the 409 body. On success, close the modal and unfreeze the editor.
5. The modal is non-dismissible by clicking outside or pressing Escape — the user must pick one option. This is intentional: the editor's `base_version` is stale and any further typing must be reconciled before continuing.

### 2.5 Settings (gear icon)

A popover/dropdown anchored to the gear icon, containing exactly two toggles:

- **Dark Mode** — toggles light/dark theme. Persisted in `localStorage`.
- **Source View** — toggles between Edit mode (side-by-side) and Obsidian-like mode. Persisted in `localStorage`.

Both preferences are per-user (browser-local), not per-page.

### 2.6 Report icon

A separate icon in the top bar (distinct from the settings gear). Clicking opens a modal:

- Brief explanation that the page may contain abusive content.
- A required dropdown for category: `Spam`, `Illegal content`, `Harassment`, `CSAM / child safety`, `Malware / phishing`, `Other`.
- An optional free-text field (max 500 chars) for context.
- Submit button.

On submit, the client POSTs to `/report` (see 3.4). Show a confirmation toast: "Report received. Thank you."

### 2.7 Read-on-never-written behavior

When a user navigates to a path that has never been written:

- The server creates the row with empty content (`""`) and `version = 0`.
- The client renders an empty editor and empty preview.
- This means a path is "claimed" the first time anyone visits it. Reads are idempotent.

---

## 3. Backend / API

### 3.1 Path validation

Paths must match the regex `^[a-zA-Z0-9/_-]{1,100}$`.

- Allowed characters: letters, digits, `/`, `_`, `-`.
- Length: 1 to 100 characters inclusive.
- Leading/trailing `/` is stripped server-side before storage and lookup (so `/notes`, `notes`, and `notes/` all map to the same path `notes`).
- Consecutive slashes (`//`) are rejected as invalid.
- Paths are case-sensitive (`Notes` and `notes` are different).

Invalid paths return `400 Bad Request`.

### 3.2 `GET /slate/{path}`

Reads a page.

- If the path does not exist, create it with `content = ""` and `version = 0`, then return it.
- Response (200):
  ```json
  { "content": "string", "version": 0 }
  ```
- Errors: `400` for invalid path.

### 3.3 `POST /slate/{path}`

Writes a page.

Request body:
```json
{
  "content": "string",
  "base_version": 0
}
```

- `content` — new markdown content. Must be ≤ **100 KB** (UTF-8 byte length). Larger payloads return `413 Payload Too Large`.
- `base_version` — version client started from.

Server logic:

1. Validate path (3.1) → `400` on failure.
2. Validate content size → `413` on failure.
3. Look up current `version` for path under `FOR UPDATE` (create row with `version = 0` if missing).
4. If row is `locked` → `423 Locked`.
5. If `base_version == current_version`: persist new content, increment version, return `200`: `{ "version": new_version }`.
6. If `base_version < current_version`: return `409 Conflict`: `{ "content": current_content, "version": current_version }`.
7. If `base_version > current_version`: return `400` (client sent version that doesn't exist).

### 3.4 `POST /report`

Submits an abuse report.

Request body:
```json
{
  "path": "string",
  "category": "spam | illegal | harassment | csam | malware | other",
  "context": "string (optional, max 500 chars)"
}
```

- Stores the report in a `reports` table with `path`, `category`, `context`, `reporter_ip`, `created_at`.
- Returns `200` with empty body on success.
- Body capped at 8 KB.

### 3.5 Takedown (DB-level)

There is no admin HTTP endpoint in v1. Takedown is performed manually against the database: set `slates.locked = TRUE` and `slates.content` to the takedown notice (constant `"This page has been removed."`). Locked rows reject `POST /slate/{path}` with `423 Locked`; `GET` still returns the notice content.

### 3.6 Other endpoints

- `GET /healthz` → `200 ok`.
- `GET /robots.txt` → `User-agent: *` / `Disallow: /`.

---

## 4. Abuse mitigation

### 4.1 Markdown sanitization

The frontend renders markdown via a sanitizing renderer (e.g., `marked` + `DOMPurify`, or `markdown-it` with HTML disabled). Required guarantees:

- No raw HTML passthrough. `<script>`, `<iframe>`, inline event handlers, `javascript:` URLs, and `data:` URLs (except images) must all be stripped.
- Links open with `rel="noopener noreferrer"` and `target="_blank"`.

This is non-negotiable — without it, the app ships stored XSS as a feature.

### 4.2 Operational

- `robots.txt` blocks all crawlers on all paths.
- No `sitemap.xml`.
- Structured JSON access logs include method, path, status, IP, and duration.
- Rate limiting and proof-of-work are not implemented in v1; abuse mitigation relies on Cloudflare/CDN in front of the deploy plus manual takedown.

---

## 5. Data model

Single primary table:

```
slates
  path          TEXT PRIMARY KEY
  content       TEXT NOT NULL DEFAULT ''
  version       INTEGER NOT NULL DEFAULT 0
  locked        BOOLEAN NOT NULL DEFAULT FALSE
  created_at    TIMESTAMP NOT NULL DEFAULT NOW()
  updated_at    TIMESTAMP NOT NULL DEFAULT NOW()
```

Reports table:

```
reports
  id            SERIAL PRIMARY KEY
  path          TEXT NOT NULL
  category      TEXT NOT NULL
  context       TEXT
  reporter_ip   TEXT NOT NULL
  created_at    TIMESTAMP NOT NULL DEFAULT NOW()
```

DB: PostgreSQL 17 (via `pgx`). Migrations live in `backend/internal/db/migrations` and run automatically on startup.

---

## 6. Frontend

### 6.1 Stack

React 19 + TypeScript + Vite SPA. Routing via `react-router-dom`. Markdown via `marked` + `DOMPurify`. Frontend and backend deploy as separate services.

### 6.2 Required behaviors recap

- Routes: `/` (homepage with path input), `/{path}` (page view, where `{path}` may contain slashes).
- On load of `/{path}`: GET the page, render content, hold `version` in memory.
- On keystroke in editor: mark dirty, debounce 800 ms, POST.
- On 409: open modal, freeze editor, handle Discard/Overwrite as in 2.4.
- View mode and dark mode preferences in `localStorage`.
- Settings popover and report modal as described in 2.5 / 2.6.
- Soft warning when content size reaches 90% of 100 KB limit (banner: "Approaching the 100 KB limit").

### 6.3 Top-bar layout

Left: Slate logo/wordmark (links to `/`).
Center: current path.
Right: save state indicator, report icon, settings gear.

---

## 7. Acceptance criteria

The implementation is complete when all of the following are true:

1. A user can navigate to `/anything-valid` and immediately start typing markdown; their text is saved within ~1 second of stopping typing.
2. Reloading the page restores the content.
3. Two browser tabs editing the same path: the second one to save sees the conflict modal and can choose Discard or Overwrite, with both behaviors working as specified.
4. Writes exceeding 100 KB are rejected with 413.
5. Markdown containing `<script>alert(1)</script>` renders as inert text, not executing JS.
6. Invalid paths (special characters, > 100 chars, empty) return 400.
7. Source View toggle switches between side-by-side and Obsidian-like modes; preference persists across page loads.
8. Dark Mode toggle works and persists across page loads.
9. Submitting a report stores a row in the `reports` table.
10. Marking `slates.locked = TRUE` in the database causes subsequent writes to that path to return 423 and reads to return the takedown notice.
11. `robots.txt` returns `User-agent: *` / `Disallow: /`.
