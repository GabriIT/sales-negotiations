# Deployment Plan: `/price-negotiation` on Ubuntu 24.04 VPS

## Summary
Deploy the app at `http://154.12.245.254/price-negotiation` using isolated Docker Compose services and an Nginx subpath reverse proxy. Do not install Go, Node, PostgreSQL, or Ollama directly on the VPS. The host only needs Docker Engine + Compose plugin, Nginx, Git, curl/CA tools, and optionally UFW.

Ollama/qwen stays local-only. On the VPS, free-text answers use the deterministic fallback path.

## Key Changes
- Add production deployment files:
  - `backend/Dockerfile` multi-stage Go build.
  - `frontend/Dockerfile` multi-stage Vite build served by Nginx.
  - `deploy/docker-compose.prod.yml` with isolated services: `postgres`, `backend`, `frontend`.
  - `deploy/nginx/price-negotiation.conf` for host Nginx routing.
  - `deploy/README.md` with full VPS install, verification, deploy, update, backup, and rollback instructions.
- Update frontend for subpath deployment:
  - Configure Vite `base` from `VITE_BASE_PATH`, defaulting locally to `/`.
  - Configure `BrowserRouter basename` from `VITE_BASE_PATH`.
  - Replace forced absolute navigation in `ScenarioPage` with router-safe navigation so `/price-negotiation/...` works.
  - Set production `VITE_API_BASE_URL=/price-negotiation/api`.
  - Keep the bilingual frontend build assets included; the `EN / 中文` toggle is compiled into the Vite bundle and does not require a backend migration.
- Update backend production config:
  - Bind backend inside Docker on `:8080`.
  - Use internal Docker DB URL: `postgres://negotiation:<password>@postgres:5432/price_negotiation?sslmode=disable`.
  - Set `CORS_ALLOWED_ORIGIN=http://154.12.245.254`.
  - Set `OLLAMA_BASE_URL=` or unreachable local default so VPS uses deterministic fallback.
- Host Nginx behavior:
  - Serve `/price-negotiation/` by proxying to frontend container on `127.0.0.1:18081`.
  - Serve `/price-negotiation/api/` by proxying to backend container on `127.0.0.1:18080/api/`.
  - Do not modify root `/` or unrelated server blocks.

## VPS Installation Plan
- Preflight checks:
  - Confirm OS: `lsb_release -a`, expect Ubuntu 24.04.
  - Inventory existing apps and listeners: `ss -ltnp`, `docker ps`, `systemctl status nginx docker`, `sudo nginx -T`.
  - Check installed versions: `docker --version`, `docker compose version`, `nginx -v`, `git --version`.
- Install only missing or incompatible host packages:
  - If Docker Engine or Compose plugin is missing, install from Docker’s official Ubuntu repository.
  - If Nginx is missing, install with Ubuntu apt package `nginx`.
  - Install/verify `git`, `curl`, `ca-certificates`, `gnupg`, `ufw`.
- Isolation rules:
  - Do not expose PostgreSQL to the public internet.
  - Publish app containers only to loopback: `127.0.0.1:18080` and `127.0.0.1:18081`.
  - Use a dedicated Docker project name, network, volumes, and container names prefixed with `price-negotiation`.
  - If ports `18080` or `18081` are occupied, choose another unused loopback port and update only this app’s Nginx snippet.

## Deployment Flow
- Create `/opt/price-negotiation-app`.
- Copy or clone the repository there.
- Create `/opt/price-negotiation-app/.env.prod` with:
  - `POSTGRES_DB=price_negotiation`
  - `POSTGRES_USER=negotiation`
  - strong generated `POSTGRES_PASSWORD`
  - `DATABASE_URL=postgres://negotiation:<password>@postgres:5432/price_negotiation?sslmode=disable`
  - `API_ADDR=:8080`
  - `CORS_ALLOWED_ORIGIN=http://154.12.245.254`
  - `OLLAMA_BASE_URL=`
  - `OLLAMA_MODEL=qwen3.5:9b`
  - `VITE_BASE_PATH=/price-negotiation/`
  - `VITE_API_BASE_URL=/price-negotiation/api`
- Build and start:
  - `docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d --build`
- Initialize DB:
  - Apply `backend/migrations/001_init.sql`.
  - Apply `backend/seeds/seed.sql`.
- Install Nginx route:
  - Add `/etc/nginx/snippets/price-negotiation.conf` or a dedicated include file.
  - Include it in the active default/server block for `154.12.245.254`.
  - Validate with `sudo nginx -t`.
  - Reload with `sudo systemctl reload nginx`.

## Test Plan
- Local before deployment:
  - `cd backend && go test ./...`
  - `cd frontend && npm run lint && npm run build`
  - Build production images locally if Docker is available.
- VPS verification:
  - `docker compose ps` shows healthy app services.
  - `curl http://127.0.0.1:18080/api/health` returns OK.
  - `curl -I http://127.0.0.1:18081/` returns frontend HTML.
  - `curl http://154.12.245.254/price-negotiation/api/health` returns OK.
  - Browser opens `http://154.12.245.254/price-negotiation`.
  - Browser header shows the `EN / 中文` toggle, Chinese UI persists after refresh, and nested routes still work under `/price-negotiation`.
  - Complete one scenario end-to-end.
  - Confirm dashboard and result pages work after hard refresh on nested routes.
- Safety checks:
  - Confirm no public DB port: `ss -ltnp | grep 5432` should not show a public app DB listener.
  - Confirm Nginx root and unrelated apps still respond as before.
  - Confirm only this app’s Nginx include changed.

## Deployment README Contents
Create `deploy/README.md` with:
- VPS prerequisites and user assumptions.
- Exact preflight commands to inspect existing Docker/Nginx/apps.
- Safe install commands for missing Docker Engine, Compose plugin, Nginx, Git, and firewall tools.
- `.env.prod` template with placeholders.
- Build/start/migrate/seed commands.
- Nginx subpath config and reload instructions.
- Update process: pull code, rebuild services, migrate, smoke test.
- Backup/restore process for PostgreSQL Docker volume.
- Rollback process to previous image or previous git revision.
- Troubleshooting for port conflicts, Nginx 404 on subroutes, API 502, DB connection failures, and CORS.

## Assumptions
- Deployment uses HTTP by IP only, not HTTPS, because no domain name was provided.
- Existing VPS apps must not be changed except adding one Nginx subpath route.
- Ollama is not installed on the VPS; free-text assessment falls back to deterministic scoring there.
- Docker Compose is the production runtime to avoid host Go/Node/Postgres version conflicts.
- Sources checked for installation guidance: Docker Engine Ubuntu docs, Docker Compose plugin docs, and Ubuntu’s Nginx install tutorial.
- UI localization is source-bundled in the frontend. Scenario seed data remains English unless localized scenario records are added later.
