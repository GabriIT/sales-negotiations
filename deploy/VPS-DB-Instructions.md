# VPS Database Instructions

These commands are for the deployed app on the VPS at `154.12.245.254`.

## 1. SSH Into The VPS

```bash
ssh contabo-night
```

Go to the deployed app directory:

```bash
cd /opt/price-negotiation-app
```

## 2. Check Database Container

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod ps
```

You should see:

```text
price-negotiation-postgres
price-negotiation-backend
price-negotiation-frontend
```

## 3. Open PostgreSQL Shell

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec postgres \
  psql -U negotiation -d price_negotiation
```

Useful `psql` commands:

```sql
\dt
```

```sql
SELECT COUNT(*) FROM scenarios;
```

```sql
SELECT id, level, title
FROM scenarios
ORDER BY level, id;
```

```sql
SELECT id, user_name, scenario_id, state, created_at
FROM sessions
ORDER BY created_at DESC
LIMIT 10;
```

```sql
SELECT session_id,
       scorecard->>'totalScore' AS score,
       scorecard->>'grade' AS grade,
       created_at
FROM scorecards
ORDER BY created_at DESC
LIMIT 10;
```

Exit:

```sql
\q
```

## 4. Run One-Off Queries

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation \
  -c "SELECT COUNT(*) FROM scenarios;"
```

Recent completed scorecards:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation \
  -c "SELECT session_id, scorecard->>'totalScore' AS score, scorecard->>'grade' AS grade FROM scorecards ORDER BY created_at DESC LIMIT 10;"
```

## 5. Backup Before Reset

```bash
mkdir -p backups
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  pg_dump -U negotiation -d price_negotiation \
  > backups/price_negotiation_$(date +%Y%m%d_%H%M%S).sql
```

List backups:

```bash
ls -lh backups/
```

## 6. Reset Database

This deletes all app tables and data, then recreates schema and seed scenarios.

Drop and recreate schema:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation \
  -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
```

Apply migrations:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation \
  < backend/migrations/001_init.sql
```

Apply seed data:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation \
  < backend/seeds/seed.sql
```

Verify scenario count:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation \
  -c "SELECT COUNT(*) FROM scenarios;"
```

Expected count:

```text
8
```

## 7. Restart Backend After Reset

Usually not required, but safe:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod restart backend
```

Verify backend:

```bash
curl http://127.0.0.1:18080/api/health
```

Verify public API:

```bash
curl http://154.12.245.254/price-negotiation/api/health
```

Verify public scenarios:

```bash
curl http://154.12.245.254/price-negotiation/api/scenarios
```

## 8. Restore From Backup

Use this only when you intentionally want to replace current DB data.

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod exec -T postgres \
  psql -U negotiation -d price_negotiation \
  < backups/<backup-file>.sql
```

Then restart backend:

```bash
docker compose -f deploy/docker-compose.prod.yml --env-file .env.prod restart backend
```

