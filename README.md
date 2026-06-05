# Slate

Anonymous, path-addressable markdown notepad. Open a URL, write markdown, share the URL.

Inspired by [Dontpad](http://dontpad.com), with a markdown renderer.

See [`spec.md`](spec.md) for the full product/API specification.

## Stack

| Layer | Tech |
|-------|------|
| Frontend | React 19 + TypeScript + Vite, `react-router-dom`, `marked`, `DOMPurify` |
| Backend | Go 1.22 stdlib `net/http`, `pgx/v5` |
| Database | PostgreSQL 17 |

## Repository layout

```
backend/        Go API server, packaged by feature:
                  cmd/api          entrypoint, TCP listener, panic-recovery middleware, health/robots
                  internal/slate   slate domain: Path value object, Slate, handler, Postgres repo
                  internal/report  report domain: Category value object, handler, repo (imports slate.Path)
                  internal/config  env config
                  internal/db      pgx pool + migrations
frontend/       Vite SPA (src/{pages,components,hooks,lib,workers})
compose.yaml    Local Postgres for development
spec.md         Product requirements and API contract
```

## Getting started

### Prerequisites

- Go 1.22+
- Node.js 22+
- Docker (for the local Postgres in `compose.yaml`)

### 1. Start Postgres

```sh
docker compose up -d db
```

### 2. Run the backend

```sh
cd backend
export DATABASE_URL='postgres://slate:slate@localhost:5432/slate?sslmode=disable'
make run
```

The server listens on `127.0.0.1:8080` by default and applies migrations on
startup.

### 3. Run the frontend

```sh
cd frontend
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
| `ADDR` | `127.0.0.1:8080` | TCP address the backend listens on. |
| `DATABASE_URL` | _(required)_ | Postgres DSN |

This is a dev-only setup: the backend listens on a local TCP port, the abuse
report `reporter_ip` comes straight from the connecting peer, and there is no
CORS config (the frontend is same-origin via the Vite dev proxy).

## API

All routes are unprefixed.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/slate/{path}` | Read a page. Unwritten paths return an empty slate without creating a row. |
| `POST` | `/slate/{path}` | Write a page; body `{ content, base_version }`. Returns `409` with current state on conflict, `423` when locked. |
| `POST` | `/report` | Submit an abuse report. |
| `GET` | `/healthz` | Liveness probe. |
| `GET` | `/robots.txt` | Disallows all crawlers. |

Path regex: `^[a-zA-Z0-9/_-]{1,100}$`. Leading/trailing slashes are stripped; `//` is rejected.

## Development

Backend:

```sh
cd backend
make fmt vet test
```

Frontend:

```sh
cd frontend
npm run lint
npm run build
```

CI runs the same checks on every push and PR.
