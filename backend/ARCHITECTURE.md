# Slate Backend — Engineer's Guide

A walkthrough of the Slate backend for engineers who are new to Go (or new to
this project). Read top-to-bottom the first time; later, jump to the section
you need.

---

## 1. What this service does

Slate is an anonymous, path-addressable markdown notepad. The backend exposes
a small JSON HTTP API that the frontend (a separate SPA) talks to:

| Method | Path                              | Purpose                                |
| ------ | --------------------------------- | -------------------------------------- |
| GET    | `/api/slate/{path...}`            | Read a page (creates empty if missing) |
| POST   | `/api/slate/{path...}`            | Write a page (requires PoW token)      |
| GET    | `/api/pow/challenge`              | Fetch current proof-of-work challenge  |
| POST   | `/api/report`                     | Submit an abuse report                 |
| POST   | `/api/admin/takedown/{path...}`   | Admin kill switch (bearer token)       |
| GET    | `/robots.txt`                     | Block all crawlers                     |
| GET    | `/healthz`                        | Liveness probe                         |

The full product requirements are in `../spec.md`. Read that first if you have
not already — every behavior in this codebase exists because the spec asked
for it.

---

## 2. Prerequisites

You need:

- **Go 1.22 or newer.** We use the `net/http` ServeMux path patterns
  (`{name}` and `{name...}`) introduced in 1.22.
- **Postgres 13+** running somewhere reachable.
- A POSIX shell, `make`, and `git`.

Check Go version:

```sh
go version
```

If you have never installed Go, see <https://go.dev/doc/install>.

---

## 3. Quick start

```sh
cd backend
cp .env.example .env
# Edit .env: set DATABASE_URL to your Postgres, ADMIN_TOKEN to anything secret.
make tidy        # downloads dependencies into the module cache
make run         # boots the server; migrations run automatically
```

You should see JSON log lines like `{"level":"INFO","msg":"listening","addr":":8080"}`.

Smoke test:

```sh
curl http://localhost:8080/api/slate/hello
# {"content":"","version":0}

curl http://localhost:8080/api/pow/challenge
# {"challenge":"...","difficulty":18}
```

A write requires a valid PoW token, so testing it from `curl` is awkward;
the frontend handles that automatically.

---

## 4. A tour of the codebase

```
backend/
├── cmd/
│   └── server/
│       └── main.go          ← program entrypoint; wires everything together
├── internal/                ← all application code lives here
│   ├── config/              ← reads environment variables
│   ├── db/                  ← Postgres pool + embedded SQL migrations
│   │   └── migrations/
│   │       └── 001_init.sql
│   ├── handlers/            ← HTTP handlers (one file per resource)
│   ├── middleware/          ← cross-cutting HTTP concerns (logging, recover)
│   ├── pow/                 ← proof-of-work service
│   ├── ratelimit/           ← per-IP token-bucket limiter
│   ├── storage/             ← database repositories
│   └── validate/            ← input validation (paths)
├── go.mod                   ← module declaration + direct dependencies
├── go.sum                   ← cryptographic checksums for every dependency
├── Makefile                 ← shortcut commands
└── .env.example             ← documents required env vars
```

### Why `internal/`?

In Go, any package under a directory named `internal/` can only be imported
by code rooted at the parent of that directory. So nothing outside this
module can import `internal/storage`. This is enforced by the Go compiler.
We use it to keep the public API of the module minimal — only `cmd/server`
exists outside `internal/`.

### Why one entrypoint under `cmd/`?

Convention. A repo can grow more entrypoints later (e.g., `cmd/migrate`, a
CLI for running migrations standalone) without restructuring.

---

## 5. The Go you need to know

If you have written Java, C#, or TypeScript, most of this transfers. The
gotchas:

### Packages and imports

- One directory == one package. The package name is declared at the top of
  every `.go` file (`package handlers`).
- Imports are absolute paths from the module root, e.g.
  `github.com/rafael-takahashi/slate/backend/internal/storage`.
- Capitalized identifiers are exported (public). Lowercase identifiers are
  package-private. There is no `public`/`private` keyword.

```go
type SlateRepo struct { ... }    // exported, callable from other packages
func newLRU(cap int) *lru { ... } // unexported, only visible inside `pow`
```

### Errors

Go does not throw exceptions. Functions return an `error` value as the last
return, and the caller checks it.

```go
s, err := h.Slates.GetOrCreate(ctx, path)
if err != nil {
    writeError(w, http.StatusInternalServerError, "storage error")
    return
}
```

To distinguish error kinds, define sentinel errors and use `errors.Is`:

```go
// in storage/slate.go
var ErrConflict = errors.New("version conflict")

// in handlers/slate.go
switch {
case errors.Is(err, storage.ErrConflict): // 409 path
case errors.Is(err, storage.ErrLocked):   // 423 path
}
```

### Contexts

Every request handler receives an `*http.Request`. Pull the context off of
it with `r.Context()` and pass it down to anything that does I/O (database
calls, HTTP clients). When the client disconnects, the context is cancelled
and the database driver aborts the in-flight query — this prevents wasted
work.

```go
err = tx.QueryRow(ctx, `SELECT ...`, path).Scan(&s.Content, &s.Version)
```

Never store a context in a struct. Always pass it as the first argument.

### Goroutines and channels

Used sparingly here. `cmd/server/main.go` starts the HTTP server in a
goroutine so the main goroutine can wait for SIGINT/SIGTERM:

```go
go func() {
    if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
        ...
    }
}()
<-ctx.Done()         // blocks until the signal context is cancelled
srv.Shutdown(...)
```

The rate limiter package starts a background GC goroutine to evict stale
per-IP buckets. That is the extent of concurrency in this service — every
request handler is itself a goroutine spawned by `net/http`, but you do not
need to spawn additional ones.

### Pointers and receivers

Methods can be defined on a value or a pointer to a value:

```go
func (h *SlateHandler) Get(w http.ResponseWriter, r *http.Request) { ... }
```

The `h *SlateHandler` is the **receiver** — the equivalent of `this`. We
use pointer receivers everywhere because handlers carry mutable state
(database pools, limiters) that must not be copied.

### Interfaces

Interfaces in Go are satisfied implicitly. Any type with the right method
set satisfies the interface — no `implements` keyword. The standard library
relies on this heavily; for example, anything with `ServeHTTP(http.ResponseWriter, *http.Request)`
is an `http.Handler`.

We do not define many of our own interfaces in this project. Prefer concrete
types until you actually need to swap implementations (e.g., for tests).

---

## 6. Request lifecycle, end to end

Take a `POST /api/slate/notes/today` write as an example.

1. **TCP arrives.** `net/http` accepts the connection and matches the
   route in `cmd/server/main.go`:
   ```go
   mux.HandleFunc("POST /api/slate/{path...}", slateH.Post)
   ```
   The `{path...}` syntax matches one or more URL segments and exposes them
   via `r.PathValue("path")`.

2. **Middleware wraps the handler.** In `main.go`:
   ```go
   handler := middleware.Recover(logger, middleware.Logger(logger, mux))
   ```
   The chain is outermost → innermost: Recover catches panics, Logger logs
   the request, then the mux dispatches to `slateH.Post`. Each middleware
   is a function that takes an `http.Handler` and returns one.

3. **Handler runs** (`internal/handlers/slate.go`, `Post`):
   1. Extract client IP via `middleware.ClientIP(r)`.
   2. Validate and normalize the path (`validate.NormalizePath`). Trim
      slashes, reject `//`, check the regex.
   3. Wrap the body in `http.MaxBytesReader` so a malicious client cannot
      stream gigabytes at us. Decode JSON.
   4. Verify the PoW token (`h.PoW.Verify`).
   5. Apply per-IP write rate limit (`h.WriteRL.Allow`).
   6. Check content size against the 100 KB cap.
   7. Call `h.Slates.Write(ctx, path, content, baseVersion)`.

4. **Repository runs** (`internal/storage/slate.go`, `Write`):
   1. Open a Postgres transaction.
   2. `SELECT ... FOR UPDATE` the row (creates with `INSERT` if missing).
   3. Compare `baseVersion` against the row's current version:
      - locked? return `ErrLocked`
      - base ahead? return `ErrBadBase`
      - base behind? return `ErrConflict`
      - equal? `UPDATE` content, bump version, commit, return new version.

5. **Handler maps the result to HTTP**:
   ```go
   case errors.Is(err, storage.ErrConflict):
       current, _ := h.Slates.GetOrCreate(r.Context(), path)
       writeJSON(w, http.StatusConflict, slateResponse{...})
   ```

6. **Response written.** Logger middleware records `{method, path, status,
   ip, dur_ms}`.

A `GET` is the same shape, minus PoW and the rate limiter is the read one,
not the write one. A `POST /api/report` is even simpler — no PoW, no
optimistic concurrency, just validate and insert.

---

## 7. Key concepts in this codebase

### 7.1 Optimistic concurrency (the `version` column)

Two browser tabs on the same path can both have edits. We do not lock the
row across HTTP requests. Instead:

- Every `GET` returns `{content, version}`.
- Every `POST` sends `{content, base_version}` — the version the client
  started from.
- The server only accepts the write if `base_version == current_version`.
- On mismatch (`base_version < current_version`), return `409 Conflict`
  with the **current** content and version. The frontend opens a modal
  and asks the user to discard or overwrite.

The transaction in `storage.SlateRepo.Write` uses `SELECT ... FOR UPDATE`
to serialize concurrent writers on the same row. Without it, two writers
with the same `base_version` could both pass the check and one would
silently lose.

### 7.2 Proof of work (`internal/pow`)

To make automated spam expensive, every write must include a `pow` token.
The flow:

1. Client fetches `GET /api/pow/challenge` → `{challenge, difficulty}`.
2. Client finds a `nonce` such that `sha256(challenge || path || nonce)`
   has `difficulty` leading zero bits. At difficulty 18, this takes ~250 ms
   on a modern laptop. The frontend does this in a Web Worker.
3. Client sends `pow: "{challenge}:{nonce}"` in the write body.
4. Server recomputes the hash, verifies the leading bits, verifies the
   challenge is in the active set, and rejects replays via an LRU cache.

**Rotation.** Challenges rotate every 10 minutes. The server keeps the two
most recent challenges valid so a client that fetched the old challenge
right before rotation does not get rejected.

**Replay.** Each `(challenge, path, nonce)` triple is single-use. The LRU
holds 100k entries — enough to outlast the rotation window at any
plausible write rate.

### 7.3 Rate limiting (`internal/ratelimit`)

A token-bucket limiter per IP, three independent buckets:

- writes: 30/min, burst 10
- reads: 300/min, burst 50
- reports: 5/min, burst 5

Uses `golang.org/x/time/rate` under the hood. Bucket state lives in a map
in memory. A background goroutine evicts entries unseen for 15 minutes so
the map does not grow forever.

This is fine for a single-instance deployment. If you ever scale out to
multiple replicas, you must move the bucket state to a shared store
(Redis) — otherwise each replica enforces its own bucket and the effective
limit multiplies by the replica count.

### 7.4 Migrations (`internal/db`)

We do **not** use a migration framework. SQL files live under
`internal/db/migrations/` and are embedded into the binary at compile time
with `//go:embed`. On startup, `db.Migrate` reads them in lexical order and
runs each one in its own transaction.

Every statement uses `IF NOT EXISTS`, so re-running is safe (idempotent).
This is the simplest thing that works. If you outgrow it (need
down-migrations, need a tracked migrations table), reach for `golang-migrate`
or `goose`.

### 7.5 Middleware

Middleware in `net/http` is just a function:

```go
func Logger(logger *slog.Logger, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // ...before the handler runs...
        next.ServeHTTP(w, r)
        // ...after the handler runs...
    })
}
```

Compose by wrapping: `Recover(Logger(mux))`. The outermost wrapper runs
first on the way in and last on the way out.

We use `statusRecorder` to capture the response status code so the logger
can include it. Standard `http.ResponseWriter` does not expose the status
after `WriteHeader` is called.

---

## 8. Worked example: adding a new endpoint

Suppose you want `GET /api/slate/{path...}/history` returning the last N
versions. Steps:

### 8.1 Decide the contract

```
GET /api/slate/{path...}/history
→ 200 { "versions": [{ "version": 1, "updated_at": "..." }, ...] }
→ 400 if path invalid
```

You will need a new column or a separate `slate_versions` table to make
this real. Assume a new table for the example.

### 8.2 Add a migration

Create `internal/db/migrations/002_slate_versions.sql`:

```sql
CREATE TABLE IF NOT EXISTS slate_versions (
    path        TEXT NOT NULL,
    version     INTEGER NOT NULL,
    content     TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (path, version)
);
```

Files in `migrations/` are picked up automatically because of the embed
directive in `db.go`. Use a numeric prefix so lexical order matches
intent.

You also need to insert a row in this table inside `SlateRepo.Write`
whenever a successful update happens.

### 8.3 Add a repository method

In `internal/storage/slate.go`:

```go
type SlateVersion struct {
    Version   int
    UpdatedAt time.Time
}

func (r *SlateRepo) History(ctx context.Context, path string, limit int) ([]SlateVersion, error) {
    rows, err := r.pool.Query(ctx,
        `SELECT version, created_at FROM slate_versions
         WHERE path = $1 ORDER BY version DESC LIMIT $2`,
        path, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var out []SlateVersion
    for rows.Next() {
        var v SlateVersion
        if err := rows.Scan(&v.Version, &v.UpdatedAt); err != nil {
            return nil, err
        }
        out = append(out, v)
    }
    return out, rows.Err()
}
```

Always `defer rows.Close()` and always check `rows.Err()` after the loop.
Forgetting either leaks connections from the pool.

### 8.4 Add the handler

In `internal/handlers/slate.go`:

```go
func (h *SlateHandler) History(w http.ResponseWriter, r *http.Request) {
    if !h.ReadRL.Allow(middleware.ClientIP(r)) {
        w.Header().Set("Retry-After", "1")
        writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
        return
    }
    path, err := validate.NormalizePath(r.PathValue("path"))
    if err != nil {
        writeError(w, http.StatusBadRequest, "invalid path")
        return
    }
    versions, err := h.Slates.History(r.Context(), path, 50)
    if err != nil {
        writeError(w, http.StatusInternalServerError, "storage error")
        return
    }
    writeJSON(w, http.StatusOK, map[string]any{"versions": versions})
}
```

### 8.5 Register the route

In `cmd/server/main.go`:

```go
mux.HandleFunc("GET /api/slate/{path...}/history", slateH.History)
```

Note: ServeMux's `{path...}` is greedy and only allowed at the **end** of
a pattern, so this exact pattern will not work — `{path...}/history`
would put `history` inside the captured path. You would need to redesign
the URL (e.g., `/api/slate-history/{path...}`) or capture differently.
This is the kind of thing you discover by trying. Read the ServeMux
docs: <https://pkg.go.dev/net/http#ServeMux>.

### 8.6 Test it

```sh
make run
curl http://localhost:8080/api/slate-history/notes
```

If you broke compilation, `go build ./...` will tell you. If you broke
the migration, the server will fail to boot with a clear error.

---

## 9. Worked example: adding a database migration only

1. Create `internal/db/migrations/NNN_short_description.sql`. Pick `NNN`
   one greater than the highest existing.
2. Use only idempotent statements: `CREATE TABLE IF NOT EXISTS`,
   `CREATE INDEX IF NOT EXISTS`, `ALTER TABLE ... ADD COLUMN IF NOT EXISTS`.
3. Restart the server. Migrations run on boot in lexical order.

Do not edit existing migration files in place — they have already run on
every deployed environment. Add a new file instead.

---

## 10. Testing

The scaffold does not ship tests yet (intentional — keeps the diff small).
When you add some:

- Unit tests: in the same package, file ending `_test.go`. Run with
  `go test ./...`.
- For database tests, point `DATABASE_URL` at a throwaway test database
  and call `db.Migrate` in `TestMain`. Wrap each test in a transaction
  you roll back at the end if you want isolation without truncating.
- Use the standard library `testing` package. `testify/assert` is a
  reasonable add if the team prefers it, but plain `if got != want { t.Fatalf(...) }`
  is idiomatic.

Run a single test:

```sh
go test ./internal/storage -run TestSlateWrite_Conflict -v
```

---

## 11. Common pitfalls

- **Forgetting `defer rows.Close()`**: leaks pool connections under load.
- **Not checking `rows.Err()`**: silently drops iteration errors.
- **Using `r.URL.Path` instead of `r.PathValue("path")`**: the former
  contains the full request path (`/api/slate/notes/today`); the latter
  contains only the captured segment.
- **Mutating shared structs without locking**: handlers run concurrently.
  Anything read/written from multiple requests needs a mutex (see
  `ratelimit` and `pow` for examples) or must be immutable after init.
- **Ignoring `context.Context`**: a query with no context cannot be
  cancelled when the client disconnects. Always pass `r.Context()` down.
- **`==` on errors**: prefer `errors.Is(err, ErrFoo)`. Direct `==` works
  for sentinel errors but breaks once anyone wraps them with `%w`.
- **Hand-rolling SQL string concatenation**: always use parameterized
  queries (`$1`, `$2`). pgx escapes values for you.

---

## 12. Useful commands

```sh
make run         # boot the server
make build       # compile to ./bin/server
make tidy        # sync go.mod / go.sum
make fmt         # run gofmt
make vet         # static analysis (cheap, run before pushing)
make test        # run tests

# more granular
go run ./cmd/server
go build ./...
go test ./internal/pow -v
go test -race ./...           # detect data races
go test -count=1 ./...        # disable test result caching
```

---

## 13. Where to read next

- Spec: `../spec.md`
- Go tour: <https://go.dev/tour>
- `net/http` ServeMux 1.22 patterns: <https://pkg.go.dev/net/http#ServeMux>
- pgx docs: <https://pkg.go.dev/github.com/jackc/pgx/v5>
- Effective Go (still the best style guide): <https://go.dev/doc/effective_go>

When in doubt, read the standard library source. It is short, well
commented, and the canonical example of idiomatic Go.
