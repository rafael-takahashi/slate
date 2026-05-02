# Slate

Anonymous, path-addressable markdown notepad. Open a URL, write markdown, share the URL.

Inspired by [Dontpad](http://dontpad.com), with a markdown renderer.

See [`spec.md`](spec.md) for the full product/API specification.

## Stack

| Layer | Tech |
|-------|------|
| Frontend | React 19 + TypeScript + Vite, `react-router-dom`, `marked`, `DOMPurify` |
| Backend | Go 1.22, `chi` router, `pgx/v5` |
| Database | PostgreSQL 17 |
| Deploy | Render, Neon |
| CI | GitHub Actions (`.github/workflows/ci-cd.yml`) — lint, vet, test, build |

## Repository layout

```
backend/        Go API server (cmd/api, internal/{config,db,handlers,storage,validate})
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
export ALLOWED_ORIGINS='http://localhost:5173'
make run
```

The server listens on `:8080` by default and applies migrations on startup.

### 3. Run the frontend

```sh
cd frontend
npm install
npm run dev
```

Open <http://localhost:5173>.

## Configuration

Backend env vars:

| Var | Default | Notes |
|-----|---------|-------|
| `PORT` | `8080` | HTTP listen port |
| `DATABASE_URL` | _(required)_ | Postgres DSN |
| `ALLOWED_ORIGINS` | `http://localhost:5173` | Comma-separated CORS allow-list |

## API

All routes are unprefixed.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/slate/{path}` | Read a page (creates empty row on first hit). |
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
