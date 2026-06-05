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
| Deploy | Render, Neon |
| CI | GitHub Actions (`.github/workflows/ci-cd.yml`) — lint, vet, test, build |

## Repository layout

```
backend/        Go API server, packaged by feature:
                  cmd/api          entrypoint, socket listener, panic-recovery middleware, health/robots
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

The server listens on the Unix socket `/tmp/slate.sock` by default (no TCP) and
applies migrations on startup.

### 3. Run the frontend

```sh
cd frontend
npm install
npm run dev
```

Open <http://localhost:5173>. The Vite dev server proxies `/api` to the backend
over the same Unix socket, so the app is same-origin in dev just as it is in
production behind nginx — no CORS, no `VITE_API_URL`.

## Configuration

Backend env vars:

| Var | Default | Notes |
|-----|---------|-------|
| `SOCKET_PATH` | `/tmp/slate.sock` | Unix domain socket to listen on. The backend has **no TCP listener**; nginx reaches it over this socket. In prod, e.g. `/run/slate/slate.sock`. |
| `DATABASE_URL` | _(required)_ | Postgres DSN |

The backend speaks only over a Unix socket, so the socket's filesystem
permissions are the trust boundary — there is no IP allow-list. The client IP is
read from the `X-Forwarded-For` header nginx sets. There is no CORS config (the
frontend is same-origin) and no app-level rate limiting — nginx owns the edge
(TLS, static serving, rate limiting). See [`deploy/`](deploy/) and
[`docs/backend-rewrite.md`](docs/backend-rewrite.md).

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
