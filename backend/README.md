# Slate — Backend

Go stdlib HTTP server + Postgres for the Slate markdown notepad.

## Stack

- Go 1.22+ (uses `net/http` ServeMux path patterns)
- Postgres via `jackc/pgx/v5`
- `golang.org/x/time/rate` for token-bucket rate limiting

## Layout

```
cmd/server/             entrypoint
internal/
  config/               env loading
  db/                   pgxpool + embedded migrations
  handlers/             HTTP handlers (slate, report, pow, admin, robots)
  middleware/           logging, recover, ratelimit
  pow/                  hashcash-style PoW: rotation, verify, replay LRU
  ratelimit/            per-IP token bucket
  storage/              repos for slates + reports
  validate/             path validation + normalization
```

## Run

```sh
cp .env.example .env       # set DATABASE_URL and ADMIN_TOKEN
make tidy
make run
```

Migrations run automatically on startup.

## Endpoints

- `GET  /api/slate/{path...}`           read (auto-creates with version 0)
- `POST /api/slate/{path...}`           write (requires PoW)
- `GET  /api/pow/challenge`             current challenge + difficulty
- `POST /api/report`                    submit abuse report
- `POST /api/admin/takedown/{path...}`  bearer-token admin kill switch
- `GET  /robots.txt`                    `User-agent: * / Disallow: /`
