# Price Negotiation Training App

A local full-stack training game for EMS-style price-increase negotiations. The user plays a Key Account Manager and practices value-first communication, preparation discipline, structured concessions, competitor-claim verification, and KAM ownership under pressure.

The MVP uses mock data only. It does not require OpenAI, Ollama, or any external model to run.

## Architecture

- Frontend: React, Vite, TypeScript, Tailwind CSS, React Router, TanStack Query, Zustand, Recharts.
- Backend: Go 1.22, Gin, pgx/pgxpool, slog, deterministic game/scoring services.
- Database: PostgreSQL 16 with SQL migrations and seed data.
- Agents: deterministic backend service modules for customer pressure, competitor intelligence, value proof points, policy checks, and coach feedback.

## Ubuntu Setup

Install Docker, Go 1.22+, Node.js, and npm. This workspace was validated with Go 1.22.2, Node 24.4.1, npm 11.4.2, and Docker 28.3.2.

```bash
make db-up
make migrate
make seed
cd frontend && npm install
```

This project defaults Docker PostgreSQL to host port `55432` to avoid conflicts with a system PostgreSQL on `5432`.

```bash
make db-up
make migrate
make seed
```

To use another host port, pass both values consistently:

```bash
POSTGRES_PORT=5434 DATABASE_URL="postgres://negotiation:negotiation@localhost:5434/price_negotiation?sslmode=disable" make db-up
POSTGRES_PORT=5434 DATABASE_URL="postgres://negotiation:negotiation@localhost:5434/price_negotiation?sslmode=disable" make backend-dev
```

## Run Locally

Terminal 1:

```bash
make db-up
make backend-dev
```

Terminal 2:

```bash
make frontend-dev
```

Open `http://localhost:5173`.

The frontend includes an `EN / 中文` header toggle for English and Simplified Chinese UI text. The selected language is stored in browser local storage and works without backend configuration. See `docs/localization.md` for translation maintenance notes.

## Environment

Copy `.env.example` if you want local shell configuration. Defaults are already usable for local development.

- `DATABASE_URL`
- `API_ADDR`
- `CORS_ALLOWED_ORIGIN`, comma-separated for local fallback ports such as `http://localhost:5173,http://localhost:5174`
- `OLLAMA_BASE_URL`
- `OLLAMA_MODEL`
- `OPENAI_API_KEY` is documented for future use and is not required.

## Database Commands

```bash
make db-up
make migrate
make seed
make reset-db
```

The seed file creates five mock PFAM/material families and eight playable scenarios.

## Test And Build

```bash
make backend-test
make frontend-build
```

Frontend lint:

```bash
cd frontend && npm run lint
```

## VPS Deployment

Production deployment for `http://154.12.245.254/price-negotiation` is documented in `deploy/README.md`. It uses isolated Docker Compose services and a host Nginx subpath reverse proxy.

For this subpath deployment, keep `VITE_BASE_PATH=/price-negotiation/` and `VITE_API_BASE_URL=/price-negotiation/api` in `.env.prod`; the bilingual UI is compiled into the frontend image.

## Game Mechanics

Each scenario starts with a briefing, followed by a preparation phase and deterministic negotiation rounds. Choices affect a rule-based scorecard across 10 dimensions totaling 100 points:

- Preparation discipline
- Target/minimum/walk-away clarity
- Value-first communication
- Price integrity
- Structured concession logic
- Competitor-claim verification
- Customer prioritization
- KAM ownership and escalation discipline
- Project/resource governance
- Close quality and documentation

The final result includes achieved price increase, target delta, annual value preserved, margin impact, retained volume, risk indicators, grade, exactly 10 improvement bullets, and a better-answer example.

## Local Ollama Free-Text Assessment

Choice-based answers are scored directly by deterministic rules. Free-text answers are assessed in a hybrid way:

1. The backend sends the scenario context, current customer pressure, and the user's answer to local Ollama at `OLLAMA_BASE_URL`.
2. The configured model, by default `qwen3.5:9b`, must return strict JSON labels such as `value_framed`, `competitor_claim_validated`, `counter_value_required`, and `unilateral_concession`.
3. The deterministic scoring engine converts those labels into score impact. The model does not invent point values or final scores.
4. If Ollama is unavailable or returns invalid JSON, the backend falls back to keyword-based deterministic classification.

Run Ollama locally before using free-text role play:

```bash
ollama serve
ollama pull qwen3.5:9b
```

Then run the backend with the Ollama environment values from `.env.example`. No external API key is required.

## Screenshots

Placeholder for local screenshots:

- Home/dashboard
- Level map
- Scenario briefing
- Negotiation room
- Scorecard

## Roadmap

- Login/auth with JWT
- Manager dashboard across many salespeople
- Custom scenario editor
- Upload price-increase letters and generate scenarios
- LLM role-play and voice practice
- Localized scenario seed data and multilingual role-play content
- PDF training report export
- Deployment profile for VPS/Dokku
