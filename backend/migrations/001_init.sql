CREATE TABLE IF NOT EXISTS materials (
  code TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  typical_value_story TEXT NOT NULL,
  announced_increase_pct NUMERIC(5,2) NOT NULL,
  target_increase_pct NUMERIC(5,2) NOT NULL
);

CREATE TABLE IF NOT EXISTS customers (
  id TEXT PRIMARY KEY,
  data JSONB NOT NULL
);

CREATE TABLE IF NOT EXISTS competitors (
  id TEXT PRIMARY KEY,
  data JSONB NOT NULL
);

CREATE TABLE IF NOT EXISTS scenarios (
  id TEXT PRIMARY KEY,
  level INTEGER NOT NULL,
  title TEXT NOT NULL,
  focus TEXT NOT NULL,
  difficulty TEXT NOT NULL,
  material JSONB NOT NULL,
  customer JSONB NOT NULL,
  competitor JSONB NOT NULL,
  announced_increase_pct NUMERIC(5,2) NOT NULL,
  target_increase_pct NUMERIC(5,2) NOT NULL,
  minimum_increase_pct NUMERIC(5,2) NOT NULL,
  walk_away_condition TEXT NOT NULL,
  details JSONB NOT NULL,
  rounds JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY,
  user_name TEXT NOT NULL,
  scenario_id TEXT NOT NULL REFERENCES scenarios(id),
  state TEXT NOT NULL,
  current_round INTEGER NOT NULL DEFAULT 0,
  preparation JSONB,
  score_dimensions JSONB NOT NULL,
  flags TEXT[] NOT NULL DEFAULT '{}',
  achieved_increase_pct NUMERIC(5,2) NOT NULL DEFAULT 0,
  volume_retained_pct NUMERIC(5,2) NOT NULL DEFAULT 100,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS turns (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  round_index INTEGER NOT NULL,
  decision_type TEXT NOT NULL,
  choice_id TEXT NOT NULL DEFAULT '',
  free_text TEXT NOT NULL DEFAULT '',
  customer_message TEXT NOT NULL,
  market_event TEXT NOT NULL DEFAULT '',
  score_delta INTEGER NOT NULL DEFAULT 0,
  flags TEXT[] NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS scorecards (
  session_id TEXT PRIMARY KEY REFERENCES sessions(id) ON DELETE CASCADE,
  scenario_id TEXT NOT NULL REFERENCES scenarios(id),
  scorecard JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_scenarios_level ON scenarios(level);
CREATE INDEX IF NOT EXISTS idx_sessions_scenario ON sessions(scenario_id);
CREATE INDEX IF NOT EXISTS idx_turns_session ON turns(session_id);
