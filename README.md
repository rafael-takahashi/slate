# Slate

Anonymous, path-addressable markdown notepad. Open a URL, write markdown, share the URL.

Inspired by [Dontpad](http://dontpad.com), with a markdown renderer.

## Stack

| Layer | Tech |
|-------|------|
| Frontend | React 19 + TypeScript + Vite, `react-router-dom`, `marked`, `DOMPurify` |
| Backend | Go 1.26 stdlib `net/http`, `pgx/v5` |
| Database | PostgreSQL 17 |

## Repository layout

```
main.go        Entrypoint: TCP listener, route wiring, panic-recovery middleware
config/        Env config (ADDR, DATABASE_URL)
db/            pgx pool + migrations (db/migrations/*.sql)
slate/         Slate domain: Path value object, Slate, handler, Postgres repo
report/        Report domain: Category, handler, repo, client-IP helper
middleware/    Panic-recovery middleware
ui/            Vite SPA (src/{pages,components,hooks,lib})
compose.yaml   Local Postgres for development
```

## Getting started

### Prerequisites

- Go 1.26+
- Node.js 22+
- Docker (for the local Postgres in `compose.yaml`)

### 1. Start Postgres

```sh
docker compose up -d db
```

### 2. Run the backend

```sh
export DATABASE_URL='postgres://slate:slate@localhost:5432/slate?sslmode=disable'
go run .
```

The server listens on `127.0.0.1:8080` by default and applies migrations on
startup.

### 3. Run the frontend

```sh
cd ui
npm install
npm run dev
```

Open <http://localhost:5173>. The Vite dev server proxies `/api` to the backend
on `127.0.0.1:8080`, so the app is same-origin in dev — no CORS, no
`VITE_API_URL`.

## Configuration

Backend env vars:

| Var | Default | Notes |
|-----|---------|-------|
| `ADDR` | `127.0.0.1:8080` | TCP address the server listens on. |
| `DATABASE_URL` | _(required)_ | Postgres DSN |
| `REAL_IP_HEADER` | _(empty)_ | Reverse-proxy header trusted to carry the client IP on abuse reports (e.g. `X-Real-IP`). Leave unset unless the backend is reachable only through the proxy — the header is attacker-controlled otherwise. |

Abuse reports older than 90 days are deleted by a daily sweep so reporter IPs
are not retained indefinitely.

## Deployment

The backend is meant to run behind a reverse proxy (nginx), which owns the
concerns the app deliberately does not implement:

- **Rate limiting** — the API has no built-in throttle; without one, anonymous
  writes allow unbounded database growth. Use `limit_req` on the POST routes
  and return `429` with a `Retry-After` header (the UI already handles both).
- **Content-Security-Policy** — the app does not set a CSP because the Vite
  dev server needs inline scripts. Serve the built UI with one as a backstop
  against sanitizer bypasses, e.g.:

  ```
  add_header Content-Security-Policy "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'" always;
  ```
- **Client IPs** — set `proxy_set_header X-Real-IP $remote_addr;` and
  `REAL_IP_HEADER=X-Real-IP` so abuse reports record the real client instead
  of the proxy. Keep `ADDR` bound to localhost so the header cannot be
  spoofed by direct connections.

The API itself sets `X-Content-Type-Options: nosniff` on all responses.

## API

All routes are unprefixed.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/slate/{path}` | Read a page. Unwritten paths return an empty slate without creating a row. |
| `POST` | `/slate/{path}` | Write a page; body `{ content, base_version }`. Returns `409` with current state on conflict, `423` when locked. |
| `POST` | `/report` | Submit an abuse report. |

Path regex: `^[a-zA-Z0-9/_-]{1,100}$`. Leading/trailing slashes are stripped; `//` is rejected.
