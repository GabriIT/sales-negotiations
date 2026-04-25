POSTGRES_PORT ?= 55432
DATABASE_URL ?= postgres://negotiation:negotiation@localhost:$(POSTGRES_PORT)/price_negotiation?sslmode=disable
PSQL := docker compose exec -T postgres psql -U negotiation -d price_negotiation

.PHONY: db-up db-down migrate seed reset-db backend-dev frontend-dev backend-test frontend-build

db-up:
	POSTGRES_PORT=$(POSTGRES_PORT) docker compose up -d postgres

db-down:
	docker compose down

migrate:
	$(PSQL) -f /dev/stdin < backend/migrations/001_init.sql

seed:
	$(PSQL) -f /dev/stdin < backend/seeds/seed.sql

reset-db:
	$(PSQL) -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
	$(MAKE) migrate
	$(MAKE) seed

backend-dev:
	cd backend && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api

frontend-dev:
	cd frontend && npm run dev

backend-test:
	cd backend && go test ./...

frontend-build:
	cd frontend && npm run build
