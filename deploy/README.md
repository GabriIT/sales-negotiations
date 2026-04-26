# VPS Deployment: Price Negotiation App

This guide deploys the app at:

```text
http://154.12.245.254/price-negotiation
```

The deployment uses Docker Compose for the app and PostgreSQL, with host Nginx as a subpath reverse proxy. Go, Node.js, PostgreSQL, and Ollama are not installed directly on the VPS for this app.

## Architecture

- Host OS: Ubuntu 24.04.
- Host services: Docker Engine, Docker Compose plugin, Nginx, Git, curl/CA tools.
- App containers:
  - `price-negotiation-postgres`
  - `price-negotiation-backend`
  - `price-negotiation-frontend`
- Public route:
  - `/price-negotiation/` -> frontend on `127.0.0.1:18081`
  - `/price-negotiation/api/` -> backend on `127.0.0.1:18080/api/`
- PostgreSQL is internal to Docker and is not exposed publicly.
- Ollama is disabled on the VPS; free-text scoring falls back to deterministic assessment.
- The frontend includes the `EN / 中文` language toggle; no database migration is required for UI translation updates.

## 1. Preflight Checks

Run these before installing anything. Save the output if the VPS already hosts other apps.

```bash
lsb_release -a
uname -a

ss -ltnp
sudo systemctl status nginx --no-pager || true
sudo systemctl status docker --no-pager || true
docker --version || true
docker compose version || true
nginx -v || true
git --version || true
curl --version || true

docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}' || true
sudo nginx -T > /tmp/nginx-before-price-negotiation.txt 2>&1 || true
```

Check that `127.0.0.1:18080` and `127.0.0.1:18081` are free:

```bash
ss -ltnp | grep -E ':18080|:18081' || true
```

If either port is occupied, choose unused loopback ports and update both `.env.prod` and `/etc/nginx/snippets/price-negotiation.conf`.

## 2. Install Missing Host Packages

Install basic tools if missing:

```bash
sudo apt-get update
sudo apt-get install -y ca-certificates curl gnupg git ufw
```

Install Nginx only if it is not installed:

```bash
if ! command -v nginx >/dev/null 2>&1; then
  sudo apt-get update
  sudo apt-get install -y nginx
  sudo systemctl enable --now nginx
fi
```

Install Docker Engine and the Compose plugin only if Docker or `docker compose` is missing. These commands follow Docker's official Ubuntu repository approach.

```bash
if ! command -v docker >/dev/null 2>&1 || ! docker compose version >/dev/null 2>&1; then
  sudo install -m 0755 -d /etc/apt/keyrings
  sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
  sudo chmod a+r /etc/apt/keyrings/docker.asc

  echo \
    "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu \
    $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}") stable" | \
    sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

  sudo apt-get update
  sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
  sudo systemctl enable --now docker
fi
```

Verify:

```bash
docker --version
docker compose version
nginx -v
```

## 3. Copy Or Clone The App

Recommended target:

```bash
sudo mkdir -p /opt/price-negotiation-app
sudo chown "$USER:$USER" /opt/price-negotiation-app
```

Copy the repository contents into `/opt/price-negotiation-app`, or clone it there:

```bash
cd /opt/price-negotiation-app
# git clone <repo-url> .
```

## 4. Create Production Environment

Create a strong DB password:

```bash
openssl rand -base64 32
```

Create `/opt/price-negotiation-app/.env.prod`:

```bash
cp deploy/.env.prod.example .env.prod
nano .env.prod
```

Set the same password in both `POSTGRES_PASSWORD` and `DATABASE_URL`.

Example:

```env
POSTGRES_DB=price_negotiation
POSTGRES_USER=negotiation
POSTGRES_PASSWORD=replace-with-a-strong-random-password

DATABASE_URL=postgres://negotiation:replace-with-a-strong-random-password@postgres:5432/price_negotiation?sslmode=disable
API_ADDR=:8080
CORS_ALLOWED_ORIGIN=http://154.12.245.254

OLLAMA_BASE_URL=
OLLAMA_MODEL=qwen3.5:9b

VITE_BASE_PATH=/price-negotiation/
VITE_API_BASE_URL=/price-negotiation/api

BACKEND_HOST_PORT=18080
FRONTEND_HOST_PORT=18081
```

Keep `.env.prod` private. It is ignored by git.

## 5. Build And Start Containers

From `/opt/price-negotiation-app`:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d --build
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod ps
```

Apply migrations and seed data:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation < backend/migrations/001_init.sql

docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation < backend/seeds/seed.sql
```

Smoke test loopback services:

```bash
curl http://127.0.0.1:18080/api/health
curl -I http://127.0.0.1:18081/price-negotiation/
```

## 6. Configure Host Nginx Subpath

Install the app snippet:

```bash
sudo cp deploy/nginx/price-negotiation.conf /etc/nginx/snippets/price-negotiation.conf
```

Add this include inside the active `server { ... }` block that serves `154.12.245.254`:

```nginx
include /etc/nginx/snippets/price-negotiation.conf;
```

Important: preserve the existing location blocks for other apps on the same IP. The current VPS uses the same host Nginx server block for routes such as `/memory-game/`, `/sentences-learn/`, `/travel`, `/cn-flash-cards`, `/RAG-mat/`, `/agentic-mat/`, and `/agentic-mat2/`. Do not replace the whole server block with a price-negotiation-only config.

The old `games-proxy` container is intentionally not the public router because host Nginx owns port `80`. If it is present, it should not be allowed to restart and race host Nginx for the same public port.

Find active site files:

```bash
ls -la /etc/nginx/sites-enabled/
sudo nginx -T | grep -n "server_name\\|listen"
```

Validate and reload:

```bash
sudo nginx -t
sudo systemctl reload nginx
```

Public smoke tests:

```bash
curl http://154.12.245.254/price-negotiation/api/health
curl -I http://154.12.245.254/price-negotiation/
```

Open:

```text
http://154.12.245.254/price-negotiation
```

In the browser, switch the header toggle from `EN` to `中文`, refresh the page, and confirm the selected language persists.

## 7. Safety Checks

Confirm Postgres is not public:

```bash
ss -ltnp | grep 5432 || true
docker ps --format 'table {{.Names}}\t{{.Ports}}'
```

Expected app ports:

```text
price-negotiation-backend   127.0.0.1:18080->8080/tcp
price-negotiation-frontend  127.0.0.1:18081->80/tcp
price-negotiation-postgres  5432/tcp
```

Confirm existing apps still work:

```bash
curl -I http://154.12.245.254/
sudo nginx -T > /tmp/nginx-after-price-negotiation.txt 2>&1
diff -u /tmp/nginx-before-price-negotiation.txt /tmp/nginx-after-price-negotiation.txt | less
```

The diff should show only the new include/snippet for this app.

## 8. Update Deployment

From `/opt/price-negotiation-app`:

```bash
git pull
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d --build

docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation < backend/migrations/001_init.sql

curl http://127.0.0.1:18080/api/health
curl http://154.12.245.254/price-negotiation/api/health
```

Only rerun `backend/seeds/seed.sql` when you intentionally want to reset seed data.

For frontend-only updates such as UI translations, rebuilding the containers is enough; do not reset or reseed the database.

## 9. Backup And Restore

Backup:

```bash
mkdir -p backups
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  pg_dump -U negotiation -d price_negotiation > backups/price_negotiation_$(date +%Y%m%d_%H%M%S).sql
```

Restore:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation < backups/<backup-file>.sql
```

## 10. Rollback

Rollback to a previous git revision:

```bash
git log --oneline -5
git checkout <previous-commit>
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod up -d --build
```

Rollback Nginx:

```bash
sudo rm /etc/nginx/snippets/price-negotiation.conf
sudo nginx -t
sudo systemctl reload nginx
```

Stop only this app:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod down
```

Remove this app and its DB volume only when you are certain:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod down -v
```

## 11. Troubleshooting

API returns 502:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod logs backend
curl http://127.0.0.1:18080/api/health
```

Frontend returns 404 on refresh:

```bash
curl -I http://127.0.0.1:18081/price-negotiation/sessions/test
sudo nginx -T | grep -n "price-negotiation"
```

DB connection failure:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod ps
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod logs postgres
grep DATABASE_URL .env.prod
```

CORS errors:

```bash
grep CORS_ALLOWED_ORIGIN .env.prod
```

For IP-only HTTP deployment it should be:

```env
CORS_ALLOWED_ORIGIN=http://154.12.245.254
```

Free-text scoring is slow:

```bash
grep OLLAMA_BASE_URL .env.prod
```

On the VPS it should be empty:

```env
OLLAMA_BASE_URL=
```
