# Backend Rewrite & Self-Hosting Plan

Status: **Implemented** · Owner: @rafael-takahashi · Last updated: 2026-06-04

Goal: rewrite the Slate backend with security as a first-class concern, drop the
`chi`/`cors` dependencies in favor of the standard library, and move off Render
onto a self-managed VPS.

> **Edge decision (update):** the VPS uses **nginx** as the reverse proxy. nginx
> terminates TLS, serves the built React SPA, and proxies `/api/*` to the
> Go backend over a **Unix socket** (stripping the prefix). Because nginx is a far
> better, battle-tested layer for it, **nginx owns rate limiting** (`limit_req`)
> and the frontend is served **same-origin**, so the backend has **no rate
> limiter and no CORS** — both were removed. The backend keeps the parts that
> are partly domain concerns: client-IP resolution (the real IP is recorded in
> abuse reports and logs) and input validation. Config lives in
> [`deploy/nginx/`](../deploy/nginx/). This is the "choose which side of the
> seam owns each concern" principle: rate limiting is pure infra → nginx; IP
> resolution leaks into domain data → stays in the app.

---

## 1. Motivation

The current backend (`chi` router + Render deploy) works but has gaps surfaced
during a security pass:

- **No rate limiting at the app layer.** The spec defers this to "Cloudflare/CDN
  in front of the deploy," but there is no Cloudflare/Render proxy config in the
  repo, so in practice there is currently *no* throttling anywhere.
- **Unauthenticated unbounded row creation.** `GET /slate/{path}` inserts a DB
  row on first hit, so anyone can flood the database with empty rows by GETting
  random paths.
- **`middleware.RealIP` trusts spoofable headers.** `X-Forwarded-For` /
  `X-Real-IP` are honored unconditionally, so logged + stored IPs (abuse
  `reporter_ip`) are attacker-controlled unless a trusted proxy overwrites them.
- Dependency on a managed platform we don't fully control.

The rewrite is a chance to fix these structurally rather than patch them.

---

## 2. Design principles

1. **Standard library first.** `net/http` with Go 1.22+ pattern-based routing
   (`mux.HandleFunc("POST /slate/{path...}", ...)`). No `chi`, no `go-chi/cors`.
   `pgx/v5` stays (stdlib has no good Postgres driver).
2. **Explicit trust boundaries.** The app assumes it sits behind exactly one
   reverse proxy we control (Caddy/nginx). IP extraction trusts forwarded headers
   *only* from that proxy's address, never from arbitrary clients.
3. **Defense in depth.** App-level rate limiting exists even though the proxy
   also limits — never rely on a single layer.
4. **Fail closed.** Unknown paths, oversized bodies, and malformed input are
   rejected before touching the database.
5. **Keep the API contract stable.** Same routes, same status codes
   (`409`/`423`/`413`), so the frontend needs no changes. See `spec.md` §3.

---

## 3. Architecture

### 3.1 Routing (stdlib)

Replace `chi.NewRouter()` with `http.NewServeMux()` and Go 1.22 method+wildcard
patterns:

| Pattern | Handler |
|---------|---------|
| `GET /healthz` | liveness |
| `GET /robots.txt` | robots |
| `GET /slate/{path...}` | read |
| `POST /slate/{path...}` | write |
| `POST /report` | abuse report |

`{path...}` captures the rest of the path; it is parsed into a `slate.Path`
value object (`internal/slate`), which trims slashes, rejects `//`, and enforces
the regex `^[a-zA-Z0-9/_-]{1,100}$`. The `report` domain reuses `slate.Path`
(a report references a slate).

### 3.2 Middleware

The app keeps **one** middleware — `recoverer` (in `cmd/api/middleware.go`),
which turns a handler panic into a clean `500` instead of a dropped connection
(which nginx would surface as a 502). Everything else an edge proxy does better,
so it lives in nginx, not the app:

- ~~**CORS**~~ — not needed; the SPA is served same-origin.
- ~~**RateLimit**~~ — nginx `limit_req` (§4.2).
- ~~**SecurityHeaders**~~ — nginx sets them on the HTML (where they matter) and,
  by inheritance, on proxied `/api` responses; on JSON most are no-ops.
- ~~**AccessLog**~~ — nginx's access log already records method/path/status/IP/
  duration.
- ~~**RequestID**~~ — nginx has `$request_id`; not worth it on a single instance.

All of these were implemented during the rewrite, then cut once nginx was the
edge. `clientIP` is **not** middleware — it's a helper inside the `report`
package (§3.3), the only place that needs it.

### 3.3 Trusted client IP

Drop `middleware.RealIP`. The backend listens **only on a Unix socket** (§5), so
there is no peer IP and no `RemoteAddr` to match against a CIDR — an earlier
`IPResolver`/`TRUSTED_PROXIES` design was implemented then removed once we moved
to the socket. The **socket is the trust boundary**: only nginx (in the `slate`
group, socket mode `0660`) can connect, so `report`'s `clientIP` reads the client
straight from the `X-Forwarded-For` header nginx sets, taking the *rightmost*
entry (the hop the proxy attached) so a client cannot smuggle a spoofed value.

No config knob: trust is structural (the socket), not a list of addresses.

---

## 4. Security requirements

### 4.1 Stop row-creation on read  *(High)*

`GET /slate/{path}` must **not** insert. Return an empty in-memory slate
(`{content:"", version:0}`) for a non-existent path; only `INSERT` on first
`POST` (write). This removes the storage-exhaustion amplification vector.

### 4.2 Rate limiting — owned by nginx  *(High)*

**Decision:** nginx is the only rate limiter. A token-bucket limiter was first
built in Go, then removed once we settled on nginx as the edge: an
nginx-rejected request never allocates a goroutine, parses a body, or touches a
DB connection, so the edge is strictly the better layer. The backend listens on
a Unix socket and nginx is its only client, so a second in-process layer added
complexity without meaningful defense (Slate's only limit key is the client IP,
which nginx sees directly — there is no per-user/quota logic to keep in the app).

nginx config (`deploy/nginx/`):

- `limit_req_zone $binary_remote_addr` keyed on the real client IP.
- Separate zones: general `/api/` (reads + writes) and a strict `/api/report`.
- `limit_req_status 429`; `limit_conn` caps concurrent connections.
- `client_max_body_size 1m` rejects oversized bodies at the edge.

### 4.3 Body & input limits

- Keep `http.MaxBytesReader`. Re-check the JSON-escape expansion math: a 100 KB
  payload of escaped chars (`\uXXXX`) can be ~6× larger as JSON. Size the body
  slack so legitimate max-size content isn't rejected before the content check.
- Validate `category` against the allow-list; cap `context` length (decide
  bytes vs. chars — spec says chars).

### 4.4 Security headers

All set by **nginx** (`deploy/nginx/slate.conf`), not the app — they matter on
the served HTML, and nginx inherits them onto proxied `/api` responses too:

- `X-Content-Type-Options: nosniff`
- `Referrer-Policy: no-referrer`
- `X-Frame-Options: DENY`
- `Content-Security-Policy` for the frontend (tight; markdown is sanitized
  client-side via `marked` + `DOMPurify` — non-negotiable per spec §4.1).
- `Strict-Transport-Security` (the proxy terminates TLS).

### 4.5 Database

- All queries parameterized (already true — keep it).
- Run the app as a Postgres role with least privilege (no DDL at runtime if
  migrations are applied out-of-band; otherwise a migrate-only step).
- Connection pool limits via `pgxpool` config.

---

## 5. VPS deployment

Moving off Render to a self-managed VPS.

### 5.1 Topology

```
Internet ──TLS──> nginx ──unix socket──> slate-api (systemd) ──> Postgres
                  - terminates TLS (LE)   /run/slate/slate.sock    localhost / private net
                  - serves built React SPA (/), history fallback
                  - proxies /api/* (prefix stripped) to the backend
                  - rate limiting (limit_req), HSTS, CSP
                  - sets X-Forwarded-For = real client
```

- Backend has **no TCP listener** — only the Unix socket. Nothing on the network
  can reach it; the socket's `0660` permissions (nginx in the `slate` group) are
  the boundary.
- Client IP comes from nginx's `X-Forwarded-For` (needed for accurate report
  `reporter_ip` and access logs); trust is the socket, not an IP list.
- Config: [`deploy/nginx/slate.conf`](../deploy/nginx/slate.conf) +
  [`deploy/nginx/snippets/slate-proxy.conf`](../deploy/nginx/snippets/slate-proxy.conf).

### 5.2 Decisions

- **Reverse proxy: nginx** (decided). Serves the SPA + proxies `/api` + rate
  limits. Frontend is same-origin, so CORS is gone.
- **Postgres:** _open_ — self-hosted on the VPS vs. keep Neon (managed backups).
- **TLS:** Let's Encrypt via certbot (HTTP-01 challenge served by nginx).

### 5.3 Process management

- `slate-api.service` systemd unit: `Restart=on-failure`, run as a dedicated
  non-root `slate` user, `NoNewPrivileges`, `ProtectSystem=strict`,
  `PrivateTmp`, read-only filesystem except needed paths.
- Env via `EnvironmentFile=/etc/slate/slate.env` (mode 0600, owned by `slate`).

### 5.4 Hardening

- UFW/nftables: allow only 22, 80, 443. Postgres bound to localhost / private.
- SSH: key-only, no root login, fail2ban.
- Unattended security upgrades.
- Postgres: backups (`pg_dump` cron or WAL archiving) + restore test.
- Log shipping / retention for the JSON access logs (abuse takedown depends on
  trustworthy IPs — see §3.3).

### 5.5 CI/CD

- Current `.github/workflows/ci-cd.yml` targets Render — rework to build a binary
  (and/or container) and deploy to the VPS (SSH + systemd restart, or a small
  pull-based deploy). Keep lint/vet/test gates.

---

## 6. Migration checklist

- [x] Re-implement router on `net/http` (Go 1.22 patterns), drop `chi` + `cors`.
- [x] Middleware trimmed to just `recoverer` (panic → 500); access logging,
      security headers, request-id, CORS, rate limiting all moved to nginx.
- [x] `clientIP` from `X-Forwarded-For`; remove `RealIP`. Backend listens on a
      Unix socket (no TCP), so the socket is the trust boundary — `TRUSTED_PROXIES`
      was removed.
- [x] `GET` no longer creates rows.
- [x] Rate limiting — moved to nginx (`limit_req`); Go limiter removed.
- [x] Re-verify body-size math vs. JSON escaping (`maxBodyBytes = 6×content`).
- [x] Security headers (all in nginx: CSP/HSTS/nosniff/referrer/frame).
- [x] Same-origin frontend (Vite dev proxy + nginx); CORS removed.
- [x] Keep API contract + status codes identical (no frontend changes).
- [x] Table-driven tests (slate, report, config, cmd/api middleware,
      clientIP spoofing).
- [x] nginx config (static + SPA fallback + `/api` proxy + rate limit + CSP/TLS).
- [ ] Provision VPS: install nginx config, TLS, systemd unit, firewall,
      Postgres, backups.
- [ ] Rework CI/CD for VPS deploy.
- [ ] Cutover: DNS, smoke test, decommission Render.

---

## 7. Open questions

1. ~~Caddy vs. nginx?~~ **Decided: nginx.**
2. Self-hosted Postgres vs. keep Neon?
3. ~~In-memory rate limiter~~ — **moot; nginx owns rate limiting.** If we ever
   scale to multiple backend instances, nginx still fronts them, so the limit
   stays centralized — no shared-state problem to solve.
4. Container (Docker) on the VPS, or a bare systemd-managed binary?
5. Do we still want `/report` open to the world, or behind a light proof-of-work
   / captcha given it's spoof-prone?
