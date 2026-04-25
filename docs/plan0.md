# MVP Plan: Price Negotiation Training App

## Summary
Build a greenfield local full-stack app in `/home/gabri/apps-2026/sales-negotiation-training` using the required stack: Go 1.22 + Gin + pgx/PostgreSQL backend and React + Vite + TypeScript + Tailwind frontend. The MVP will run fully with deterministic mock agents and rule-based scoring, with optional LLM interfaces stubbed but not required.

The game will support scenario selection, preparation, multi-round negotiation decisions, deterministic customer/market responses, score calculation out of 100, outcome metrics, and exactly 10 improvement bullets tied to the scoring dimensions.

## Key Implementation Changes
- Create repository skeleton:
  - `backend/` with clean architecture packages: `api`, `game`, `agents`, `scoring`, `repository`, `models`, `config`.
  - `frontend/` with Vite React app, routes, API client, components, pages, and local game store.
  - Root files: `README.md`, `Makefile`, `docker-compose.yml`, `.env.example`, `docs/game-design.md`, `docs/prompt-templates.md`.

- Backend:
  - Use PostgreSQL tables for `materials`, `customers`, `competitors`, `scenarios`, `sessions`, `turns`, and `scorecards`.
  - Store flexible scenario details, traps, choices, and scoring metadata in JSONB.
  - Implement deterministic service modules:
    - `ScenarioOrchestratorAgent`
    - `CustomerPurchasingAgent`
    - `CompetitorMarketAgent`
    - `PricingPolicyAgent`
    - `ValuePropositionAgent`
    - `CoachAgent`
  - Implement scoring with the 10 required dimensions totaling 100 points.
  - Calculate achieved increase, delta vs target, annual value preserved, margin impact, retained volume, risk metrics, and grade.
  - Generate exactly 10 improvement bullets, one per scoring dimension.
  - Add optional LLM provider interfaces for Ollama/OpenAI wording only; scoring remains authoritative and deterministic.

- Seed data:
  - Add the 5 PFAM examples from `AGENTS.md`.
  - Add mock customers and competitors only.
  - Seed at least these 8 scenarios:
    - `level_1_standard_ht`
    - `level_1_standard_pa12`
    - `level_2_competitor_claim_gv`
    - `level_2_competitor_claim_tr`
    - `level_3_approved_alternative_ht`
    - `level_4_project_hostage_xe`
    - `level_5_internal_volume_pressure_gv`
    - `level_6_executive_escalation_ht`

- Frontend:
  - Build desktop-first serious business-game UI with neutral dark/blue/green styling and warning states for risk.
  - Pages:
    - Home/dashboard summary
    - Level map
    - Scenario briefing
    - Preparation
    - Negotiation
    - Result
    - Admin mock data view/edit page
  - Use TanStack Query for backend calls, React Router for navigation, Zustand for session-local flow state, and Recharts for score/dashboard charts.
  - Keep score feedback mostly hidden during negotiation and show full detail only on results.

## Public Interfaces
- Backend API:
  - `GET /api/health`
  - `GET /api/scenarios`
  - `GET /api/scenarios/:id`
  - `POST /api/sessions`
  - `GET /api/sessions/:id`
  - `POST /api/sessions/:id/preparation`
  - `POST /api/sessions/:id/turns`
  - `POST /api/sessions/:id/close`
  - `GET /api/sessions/:id/scorecard`
  - `GET /api/dashboard/summary`

- Root commands:
  - `make db-up`
  - `make migrate`
  - `make seed`
  - `make backend-dev`
  - `make frontend-dev`
  - `make backend-test`
  - `make frontend-build`
  - `make reset-db`

- Environment:
  - `DATABASE_URL`
  - `API_ADDR`
  - `CORS_ALLOWED_ORIGIN`
  - `OLLAMA_BASE_URL`
  - `OLLAMA_MODEL`
  - OpenAI variables documented but optional and unused by default.

## Test Plan
- Backend:
  - `go test ./...`
  - Cover scoring rules, preparation scoring, concession logic, competitor verification, escalation trap, scenario state transitions, close behavior, and exactly 10 improvement bullets.

- Frontend:
  - `npm run lint`
  - `npm run build`
  - Verify route flow manually: Home → Level Map → Scenario → Preparation → Negotiation → Result.

- End-to-end acceptance:
  - Start PostgreSQL with `make db-up`.
  - Apply migrations and seed data.
  - Start backend and frontend.
  - Complete a seeded scenario without an LLM.
  - Confirm scorecard is deterministic, has a 0–100 score, grade, metrics, dimension chart data, and exactly 10 improvement bullets.

## Assumptions
- This is a greenfield implementation; existing `AGENTS.md` and reference docs remain as source material.
- Session and score state will be persisted in PostgreSQL, not only browser memory.
- The Admin mock data page may edit local scenario records in PostgreSQL for iteration; it will not implement authentication.
- Free-text negotiation input will be stored and lightly classified with deterministic keyword rules for MVP; choice-based decisions remain the primary scored path.
- No real EMS customer, price, or confidential data will be used.
