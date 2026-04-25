# AGENTS.md — price-negotiation-app

## 1. Mission

Build a local full-stack training game named **price-negotiation-app**.

The app trains EMS salespeople to execute announced price increases with the correct commercial mindset under pressure. The user plays the role of a Key Account Manager facing customer purchasing behavior, competitor moves, project threats, alternative-material pressure, and internal temptation to protect volume by giving unjustified concessions.

The game must reinforce this principle:

> Protect price integrity and value first, even if some short-term volume is lost.

The app is not a generic sales quiz. It is a scenario-based negotiation simulator where every decision is evaluated against EMS-style sales discipline:
- value before price,
- preparation before negotiation,
- target/minimum/walk-away before meeting,
- structured concessions only,
- no unilateral discounts,
- no escalation as a way for the customer to obtain better conditions,
- customer prioritization by value rather than noise or historical relationship,
- project resources only where commercial logic is clear,
- final score with precise improvement recommendations.

Use **mock data only**. Do not include confidential real customer names, real prices, or real EMS commercial data.

---

## 2. Product concept

### Game loop

1. User starts a training session.
2. User selects or is assigned a level/scenario.
3. Scenario shows:
   - material family/PFAM,
   - announced price increase,
   - target price increase to achieve,
   - annual customer volume,
   - strategic account tier,
   - approved alternative-material risk,
   - competitor announcement and actual execution behavior,
   - current EMS value contribution,
   - ongoing Metal Replacement or solution-solving project risk,
   - customer purchaser profile and likely traps.
4. User performs a **preparation phase**:
   - check competitor signal,
   - define target/minimum/walk-away,
   - identify value drivers,
   - choose concession logic,
   - choose meeting objective.
5. User enters one or more negotiation rounds.
6. Customer agent responds with objections, traps, threats, or requests.
7. Competitor/market agent may introduce new information.
8. User chooses from multiple options or writes a short free-text response.
9. The engine scores each decision.
10. User either closes, partially closes, loses the business intentionally/unintentionally, or escalates incorrectly.
11. App displays:
    - achieved price increase,
    - margin/profit impact,
    - value-preservation score,
    - behavioral score,
    - risk score,
    - 10 improvement bullets,
    - suggested better answer.

### Main training objective

A good salesperson must not simply "keep the volume". A good salesperson protects total value and margin quality, uses application value, validates customer claims, controls the negotiation, and gives concessions only against measurable counter-value.

---

## 3. Required stack

Use the stack that fits Gabriele's usual local Ubuntu development pattern.

### Frontend
- React + Vite + TypeScript
- Tailwind CSS
- React Router
- TanStack Query for API calls
- Zustand or React Context for local game state where useful
- Recharts for score/level dashboards
- Clean component structure

### Backend
- Go 1.22+ or newer
- Gin HTTP router
- pgx/pgxpool for PostgreSQL access
- zerolog or slog for logging
- clean architecture:
  - `cmd/api`
  - `internal/api`
  - `internal/game`
  - `internal/agents`
  - `internal/scoring`
  - `internal/repository`
  - `internal/models`
  - `internal/config`

### Database
- PostgreSQL 16+ locally
- SQL migrations in `backend/migrations`
- Seed data in `backend/seeds`
- Use JSONB where scenario variables need flexibility

### Optional LLM support
The MVP must run fully with deterministic mock agents, without relying on an LLM.

Add optional LLM hooks:
- Ollama local endpoint: `OLLAMA_BASE_URL=http://localhost:11434`
- default local model variable: `OLLAMA_MODEL=qwen3.5:9b` or `llama3.2`
- optional OpenAI provider behind an interface, but do not require API keys
- deterministic fallback must always work

The LLM must not be allowed to change the authoritative scoring result. The scoring engine is rule-based. LLM can only generate richer wording for customer replies, coach feedback, and scenario flavor.

### Local run
Provide:
- `docker-compose.yml` for PostgreSQL
- `.env.example`
- `Makefile`
- `README.md`
- local setup commands for Ubuntu

Expected commands:

```bash
make db-up
make migrate
make seed
make backend-dev
make frontend-dev
```

---

## 4. Suggested repository structure

```text
price-negotiation-app/
  AGENTS.md
  README.md
  Makefile
  docker-compose.yml
  .env.example
  backend/
    go.mod
    go.sum
    cmd/
      api/
        main.go
    internal/
      api/
        routes.go
        handlers_game.go
        handlers_scenarios.go
        handlers_score.go
      agents/
        interfaces.go
        customer_agent.go
        competitor_agent.go
        coach_agent.go
        market_intel_agent.go
        llm_provider.go
        deterministic_provider.go
      game/
        engine.go
        state_machine.go
        scenario_builder.go
        turn_processor.go
      scoring/
        score.go
        rules.go
        improvement_generator.go
      repository/
        db.go
        scenario_repository.go
        session_repository.go
        score_repository.go
      models/
        material.go
        customer.go
        competitor.go
        scenario.go
        session.go
        scorecard.go
      config/
        config.go
    migrations/
      001_init.sql
    seeds/
      seed.sql
    tests/
      scoring_test.go
      scenario_engine_test.go
  frontend/
    package.json
    vite.config.ts
    index.html
    src/
      main.tsx
      App.tsx
      api/
        client.ts
        game.ts
      components/
        Layout.tsx
        ScenarioCard.tsx
        PreparationPanel.tsx
        NegotiationChat.tsx
        DecisionOptions.tsx
        ScoreRadar.tsx
        ImprovementList.tsx
        LevelMap.tsx
      pages/
        HomePage.tsx
        ScenarioPage.tsx
        SessionPage.tsx
        ResultPage.tsx
        AdminMockDataPage.tsx
      store/
        useGameStore.ts
      types/
        api.ts
      styles/
        index.css
```

---

## 5. Core domain model

### Material family / PFAM mock data

Create at least these PFAM examples:

| Code | Name | Typical value story | Announced increase | Target increase |
|---|---|---|---:|---:|
| HT | Grivory HT / PPA | High-temperature metal replacement, dimensional stability, under-hood/e-motor applications | 8% | 7.5% |
| GV | Grivory GV / PA66-GF | Stiffness, metal replacement, weight reduction, proven long-term application history | 6% | 5.5% |
| TR | Transparent PA / Grilamid TR | Optical clarity, dimensional stability, premium applications | 7% | 6.5% |
| PA12 | Grilamid PA12 | Chemical resistance, low moisture uptake, demanding fluid/connector applications | 5% | 4.5% |
| XE | Specialty solution grade | Customer-specific solution, high switching cost, engineering dependency | 10% | 9% |

### Customer variables

Each mock customer should include:

```json
{
  "id": "cust_auto_alpha",
  "name": "AutoMotion Alpha GmbH",
  "segment": "Automotive",
  "annualVolumeTons": 180,
  "currentPriceEurKg": 8.20,
  "grossMarginPct": 28,
  "strategicTier": "Strategic",
  "priceSensitivity": 0.75,
  "approvedAlternative": true,
  "alternativeReadiness": 0.55,
  "switchingCost": "high",
  "emsDesignContribution": "metal replacement bracket redesign with 18% weight reduction",
  "activeProjectRisk": true,
  "activeProjectDescription": "next-generation e-motor insulation component",
  "purchaserStyle": "aggressive_anchor",
  "relationshipStrength": 0.7,
  "technicalDependency": 0.85,
  "decisionDeadlineDays": 30
}
```

### Competitor variables

```json
{
  "id": "comp_polyx",
  "name": "PolyX Advanced Materials",
  "pfamCode": "HT",
  "announcedIncreasePct": 7.0,
  "actualExecutionPct": 3.5,
  "compromiseProbability": 0.65,
  "technicalApprovalStatusAtCustomer": "conditional",
  "knownWeakness": "lower dimensional stability after humidity exposure",
  "intelReliability": 0.72
}
```

### Scenario variables

Each scenario should combine:
- material family,
- customer,
- competitor,
- announced increase,
- target increase,
- minimum acceptable increase,
- walk-away condition,
- volume at risk,
- relationship risk,
- value proof points,
- customer traps,
- competitor traps,
- internal pressure,
- active project implications,
- recommended strategy.

---

## 6. Agent architecture

Implement agents as backend services. Agents are not autonomous external processes in the MVP. They are deterministic modules called by the game engine.

### 6.1 ScenarioOrchestratorAgent
Responsible for:
- selecting scenario,
- initializing game state,
- deciding the next event,
- ensuring difficulty progression,
- ending scenario after close/fail/max rounds.

### 6.2 CustomerPurchasingAgent
Simulates customer replies.

Purchaser behaviors:
- aggressive anchor: "Your competitor did not increase prices. Why should we accept yours?"
- relationship pressure: "After 10 years of partnership, I expected support."
- project hostage: "If you increase now, we stop the new project."
- volume threat: "We will move 50% of the business."
- escalation trap: "Let me talk to your manager."
- split-the-difference trap: "Let us meet halfway."
- urgency trap: "I need your final price today."

Inputs:
- customer profile,
- previous user decision,
- competitor state,
- current round,
- user preparation quality.

Outputs:
```json
{
  "message": "Purchaser reply text",
  "intent": "competitor_pressure",
  "pressureLevel": 0.8,
  "trapType": "unverified_competitor_claim",
  "availableChoices": ["..."]
}
```

### 6.3 CompetitorMarketAgent
Simulates market intelligence.

Responsibilities:
- provide competitor announcement data,
- provide actual execution estimate,
- introduce ambiguity,
- test whether user validates claims.

Example:
- competitor announced +7% but only executes +3.5% on low-strategic accounts;
- competitor has conditional approval but not fully approved for the critical application;
- competitor offers temporary rebate to win volume but has weaker technical support.

### 6.4 PricingPolicyAgent
Hard rule checker.

Flags:
- unilateral concession,
- price below minimum,
- concession without counter-value,
- missing walk-away,
- customer escalation used incorrectly,
- price discussion before value framing,
- failure to document deviation,
- excessive resource allocation to low-value customer,
- protection of structurally unprofitable volume.

### 6.5 ValuePropositionAgent
Generates value reminders:
- past design solution,
- metal replacement benefit,
- weight reduction,
- system cost reduction,
- validation history,
- risk reduction,
- processing support,
- application knowledge,
- global supply reliability,
- future project value.

### 6.6 CoachAgent
Generates final feedback:
- concise performance summary,
- 10 improvement bullets,
- better answer examples,
- next recommended level.

The CoachAgent must use the rule-based scorecard as source of truth.

---

## 7. Scenario levels

Create at least 6 game levels.

### Level 1 — Standard announced increase
- Customer has no approved alternative.
- Competitors also announced increases.
- Correct behavior: execute target increase with value reminder and controlled closing.

### Level 2 — Competitor claim trap
- Customer says competitor did not raise price.
- User must check market intelligence before accepting the claim.
- Correct behavior: verify, reframe, and avoid reactive discount.

### Level 3 — Approved alternative pressure
- Customer has an approved alternative for part of the business.
- Correct behavior: segment volume, protect high-value applications, maybe trade concession for longer commitment or volume guarantee.

### Level 4 — Strategic account with active project threat
- Customer threatens to stop new metal replacement project.
- Correct behavior: separate running-business price increase from new-project governance; protect price while offering structured project milestone support.

### Level 5 — Internal pressure to keep volume
- Scenario adds internal pressure from plant utilization or yearly plan.
- Correct behavior: preserve margin quality and document any exception.

### Level 6 — Executive escalation trap
- Customer requests management escalation to bypass the KAM.
- Correct behavior: KAM owns decision; internal alignment can happen, but customer must not learn that escalation improves conditions.

---

## 8. Decision node examples

Each scenario must have multiple decision nodes with 3–5 choices.

### Example: customer says competitor did not increase

Customer:
> Your competitor has not increased prices. We will not accept your 8%. You must keep last year's price or we move the business.

Choices:
1. "I understand. We can freeze price for 6 months to protect the relationship."
   - Score: bad. Unilateral concession, relationship pressure, no verification.
2. "Before discussing exceptions, I want to align on the application value and verify the competitor claim. My information is that competitors announced increases too, but execution varies by account and technical approval status."
   - Score: excellent.
3. "Let me ask my manager and come back."
   - Score: poor. Escalation trap.
4. "We can reduce the increase to 3% if you confirm the full annual volume now."
   - Score: medium only if volume commitment is measurable, but likely premature without value framing.

### Example: customer threatens project stop

Customer:
> If you apply the increase immediately, we stop the next metal replacement project.

Choices:
1. "We should not mix the running-business price correction with the new project. The current business price must reflect value already delivered. For the new project, I propose a milestone review linked to technical value and expected annual volume."
   - Score: excellent.
2. "Ok, we delay the increase until the project is completed."
   - Score: bad. Project hostage accepted.
3. "I will ask R&D to reduce work on your project."
   - Score: medium/poor. It may be correct to reprioritize, but the customer message is wrong.
4. "We can continue the project only if you accept the full increase today."
   - Score: medium. Strong, but may damage strategic account if not structured.

---

## 9. Scoring system

Total score: 100 points.

### Dimensions

1. Preparation discipline — 10
2. Target/minimum/walk-away clarity — 10
3. Value-first communication — 12
4. Price integrity — 14
5. Structured concession logic — 12
6. Competitor-claim verification — 8
7. Customer prioritization — 8
8. KAM ownership and escalation discipline — 8
9. Project/resource governance — 8
10. Close quality and documentation — 10

### Outcome metrics

Also calculate:
- achieved increase percentage,
- delta versus target,
- annual value preserved in EUR,
- estimated margin impact,
- volume retained,
- profitable volume retained,
- strategic relationship risk,
- future project risk,
- behavioral grade:
  - A: 85–100
  - B: 70–84
  - C: 55–69
  - D: below 55

### Improvement generator

Generate exactly 10 bullets at the end of each session. Each bullet should be tied to one scoring dimension.

Example:
1. Define your walk-away point before the meeting; you entered the negotiation without a minimum position.
2. Do not accept a competitor claim before validating its reliability and technical approval status.
3. Move the discussion from price to application value before considering any exception.
4. Never concede based only on relationship pressure.
5. Link every concession to measurable counter-value such as volume commitment, longer contract, payment terms, or reduced complexity.
6. Keep KAM decision authority visible; do not let the customer believe escalation improves price.
7. Separate running-business price correction from future project governance.
8. Protect high-value applications even if low-value volume is lost.
9. Document all deviations from the announced increase.
10. Close with a precise next step, date, and commitment owner.

---

## 10. API design

### Scenarios

`GET /api/scenarios`
Returns scenario list.

`GET /api/scenarios/:id`
Returns full scenario.

### Sessions

`POST /api/sessions`
Creates a new game session.

Body:
```json
{
  "userName": "Demo KAM",
  "scenarioId": "scenario_level_2_competitor_claim"
}
```

`GET /api/sessions/:id`
Returns session state.

### Preparation

`POST /api/sessions/:id/preparation`
Submits preparation decisions.

Body:
```json
{
  "targetIncreasePct": 8,
  "minimumIncreasePct": 6,
  "walkAwayCondition": "Below 5% without measurable counter-value",
  "selectedValueDrivers": ["metal replacement", "validation history", "risk reduction"],
  "competitorIntelChecked": true,
  "plannedConcession": "Only against 12-month volume commitment and reduced complexity"
}
```

### Turns

`POST /api/sessions/:id/turns`
Submits user decision.

Body:
```json
{
  "decisionType": "choice",
  "choiceId": "verify_reframe_value",
  "freeText": ""
}
```

Returns:
```json
{
  "turnId": "turn_003",
  "customerMessage": "...",
  "marketEvent": "...",
  "scoreDelta": 12,
  "flags": ["good_competitor_verification", "value_first"],
  "sessionState": "in_progress",
  "nextChoices": []
}
```

### Results

`POST /api/sessions/:id/close`
Closes session and returns scorecard.

`GET /api/sessions/:id/scorecard`
Returns final scorecard.

### Dashboard

`GET /api/dashboard/summary`
Returns aggregate mock local training data:
- completed sessions,
- average score,
- score by dimension,
- most common weaknesses,
- level completion.

---

## 11. Frontend UX requirements

### Pages

1. Home page
   - product title,
   - start training,
   - dashboard summary.

2. Level map
   - 6 levels with locked/unlocked state,
   - difficulty and main training focus.

3. Scenario briefing
   - material family,
   - customer profile,
   - price increase target,
   - competitor situation,
   - ongoing project risk,
   - strategic notes.

4. Preparation page
   - target/minimum/walk-away fields,
   - checkboxes for intelligence sources,
   - value driver selection,
   - concession plan.

5. Negotiation page
   - chat-style customer messages,
   - market/competitor alerts,
   - decision cards,
   - optional free-text input,
   - score indicators hidden or partially visible depending on mode.

6. Result page
   - total score,
   - grade,
   - achieved price increase,
   - annual EUR value preserved,
   - dimension chart,
   - 10 improvement bullets,
   - "try again" and "next level" buttons.

7. Admin mock data page
   - view/edit seed scenarios in local memory or DB,
   - useful for fast iteration.

### Visual style

- Serious business-game style.
- Use cards, badges, progress bars, and level map.
- Avoid childish visuals.
- Tone: executive training simulator.
- Colors: neutral dark/blue/green with warnings for risk.
- UI must be responsive but desktop-first.

---

## 12. Rule examples for backend scoring

Implement deterministic scoring rules. Examples:

```text
IF user concedes price AND no counter-value THEN
  -12 structured concession
  -10 price integrity
  flag unilateral_concession

IF user verifies competitor claim before responding THEN
  +8 competitor verification

IF user accepts customer claim "competitor did not increase" without checking THEN
  -8 competitor verification
  -6 preparation discipline

IF user chooses "ask my manager" as customer-facing response THEN
  -8 KAM ownership
  flag escalation_trap_failed

IF user separates active project from running price increase THEN
  +8 project governance
  +6 value-first communication

IF user defines minimum and walk-away before negotiation THEN
  +10 target/minimum/walk-away

IF achieved increase >= target increase THEN
  +14 price integrity
ELSE IF achieved increase >= minimum increase AND concession has measurable counter-value THEN
  +8 price integrity
ELSE
  -10 price integrity
```

---

## 13. Seed scenarios

Create seed data for at least 8 scenarios, including:

1. `level_1_standard_ht`
2. `level_1_standard_pa12`
3. `level_2_competitor_claim_gv`
4. `level_2_competitor_claim_tr`
5. `level_3_approved_alternative_ht`
6. `level_4_project_hostage_xe`
7. `level_5_internal_volume_pressure_gv`
8. `level_6_executive_escalation_ht`

---

## 14. Testing requirements

Create tests for:
- scoring rules,
- scenario engine transitions,
- preparation scoring,
- concession logic,
- competitor verification,
- escalation trap,
- final improvement generator returns exactly 10 bullets.

Minimum backend tests:
```bash
go test ./...
```

Minimum frontend checks:
```bash
npm run lint
npm run build
```

---

## 15. Documentation requirements

Create `README.md` with:
- purpose,
- architecture,
- local Ubuntu setup,
- environment variables,
- PostgreSQL setup,
- run commands,
- seed/reset DB commands,
- explanation of agents,
- explanation of scoring,
- sample screenshots placeholder section,
- future roadmap.

Create `docs/game-design.md` with:
- game mechanics,
- levels,
- scoring dimensions,
- example scenarios.

Create `docs/prompt-templates.md` with:
- optional LLM prompt templates for CustomerPurchasingAgent, CompetitorMarketAgent, and CoachAgent.

---

## 16. Implementation rules for Codex

When implementing:
1. Start with a clear plan.
2. Create the repository skeleton first.
3. Implement backend domain models and migrations.
4. Implement deterministic scoring before LLM hooks.
5. Implement seed data.
6. Implement API routes.
7. Implement frontend screens.
8. Add tests.
9. Add README.
10. Run build/test commands and fix errors.

Do not over-engineer multi-agent infrastructure. For MVP, agents are service modules inside the Go backend. Keep interfaces clean so external agents or LLMs can be added later.

Do not store secrets. Do not commit `.env`.

Use mock data and make the game functional end-to-end before adding advanced features.

---

## 17. Future roadmap, not required for MVP

Add these only after MVP works:
- login/auth with JWT,
- manager dashboard across many salespeople,
- PostgreSQL-stored custom scenario editor,
- upload price-increase announcement letter and generate scenarios,
- LLM-based role-play with voice,
- speech-to-text negotiation practice,
- multilingual EN/DE/IT/CN/JP support,
- export PDF training report,
- compare trainee score over time,
- deploy to VPS with Dokku.

---

## 18. Codex start prompt

Paste the following into Codex from the repository root.

```text
You are working in a new repository for a local Ubuntu full-stack app called price-negotiation-app.

Read AGENTS.md first and follow it strictly.

Goal:
Build the MVP of the price-negotiation-app: a serious business-game simulator that trains EMS salespeople to execute announced price increases while protecting price integrity, value communication, and negotiation discipline.

Use:
- React + Vite + TypeScript + Tailwind for frontend
- Go + Gin + pgx for backend
- PostgreSQL 16+ for local DB
- deterministic mock multi-agent game engine first
- optional Ollama hooks only after the deterministic version works

Please proceed in phases:
1. Create the full repository skeleton.
2. Create docker-compose.yml, .env.example, Makefile, and README.md.
3. Implement PostgreSQL migrations and seed data for at least 8 scenarios.
4. Implement Go backend models, repositories, scenario engine, deterministic agents, scoring engine, and API routes.
5. Implement React frontend pages: Home, Level Map, Scenario Briefing, Preparation, Negotiation, Result, and Dashboard.
6. Add tests for scoring and scenario transitions.
7. Run backend tests and frontend build. Fix any errors.
8. Summarize what was built and list next steps.

Important:
- The app must run locally on Ubuntu.
- The MVP must work without any OpenAI API key or Ollama model.
- Use mock data only.
- Scoring must be deterministic and rule-based.
- Final result must generate a score out of 100 and exactly 10 improvement bullets.
- Keep the interface clean so LLM/agent upgrades can be added later.
```
