# Deployment (single VPS)

Topology: **nginx** terminates TLS, serves the built React SPA, and reverse-
proxies `/api/*` to the Go backend over a **Unix domain socket**. The backend
has no TCP listener at all — it is unreachable except through the socket, whose
filesystem permissions are the trust boundary. nginx is the only rate limiter;
the app has none. See [`../docs/backend-rewrite.md`](../docs/backend-rewrite.md)
for the rationale.

```
Internet ─TLS─> nginx ─unix socket─> slate-api ─> Postgres
                       /run/slate/slate.sock
```

## Files

| Repo path | Install to |
|-----------|-----------|
| `deploy/nginx/slate.conf` | `/etc/nginx/sites-available/slate.conf` → symlink into `sites-enabled/` |
| `deploy/nginx/snippets/slate-proxy.conf` | `/etc/nginx/snippets/slate-proxy.conf` |
| `frontend/dist/*` (from `npm run build`) | `/var/www/slate/` |

Replace `slate.example.com` in `slate.conf` with the real hostname.

## Steps

1. **Build the frontend** and copy it to the web root:
   ```sh
   cd frontend && npm ci && npm run build
   sudo rsync -a --delete dist/ /var/www/slate/
   ```

2. **Build + install the backend** binary, and run it under systemd as a
   dedicated non-root `slate` user. Required env (e.g. in
   `/etc/slate/slate.env`, mode 0600):
   ```sh
   SOCKET_PATH=/run/slate/slate.sock
   DATABASE_URL=postgres://slate:...@localhost:5432/slate
   ```
   The binary applies DB migrations on startup, creates the socket with mode
   `0660`, and removes any stale socket first. Give the service a
   `RuntimeDirectory=slate` (so `/run/slate` exists, owned by the service user)
   and let **nginx reach the socket** by putting its user in the `slate` group:
   ```sh
   sudo usermod -aG slate www-data   # or 'nginx' on RHEL-family
   sudo systemctl restart nginx
   ```
   There is **no port to open** — the firewall only needs 22/80/443 inbound.

3. **Install the nginx config** and the proxy snippet (paths above), then:
   ```sh
   sudo nginx -t && sudo systemctl reload nginx
   ```

4. **TLS** via certbot (HTTP-01 challenge is served from `/var/www/certbot` per
   the `:80` server block):
   ```sh
   sudo certbot certonly --webroot -w /var/www/certbot -d slate.example.com
   ```

## Notes

- **Rate limits** live in `slate.conf` (`limit_req_zone`): general `/api/` vs. a
  strict `/api/report`. Tune the `rate=`/`burst=` values there, not in Go.
- **Client IP**: there is no peer IP over a Unix socket, so the backend reads
  the client from the `X-Forwarded-For` header nginx sets. It trusts the header
  because the socket itself is the boundary — only nginx (in the `slate` group)
  can connect. This keeps abuse-report `reporter_ip` and access logs accurate.
- **Same-origin**: the SPA calls `/api/...`; no CORS, no `VITE_API_URL`.
