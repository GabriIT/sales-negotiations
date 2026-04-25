package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"price-negotiation-app/backend/internal/models"
)

type GameRepository struct {
	db *pgxpool.Pool
}

func NewGameRepository(db *pgxpool.Pool) *GameRepository {
	return &GameRepository{db: db}
}

func (r *GameRepository) ListScenarios(ctx context.Context) ([]models.Scenario, error) {
	rows, err := r.db.Query(ctx, scenarioSelectSQL+" ORDER BY level, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var scenarios []models.Scenario
	for rows.Next() {
		scenario, err := scanScenario(rows)
		if err != nil {
			return nil, err
		}
		scenarios = append(scenarios, scenario)
	}
	return scenarios, rows.Err()
}

func (r *GameRepository) GetScenario(ctx context.Context, id string) (models.Scenario, error) {
	row := r.db.QueryRow(ctx, scenarioSelectSQL+" WHERE id=$1", id)
	return scanScenario(row)
}

func (r *GameRepository) CreateSession(ctx context.Context, session models.Session) error {
	prepJSON, _ := json.Marshal(session.Preparation)
	scoresJSON, _ := json.Marshal(session.DimensionScores)
	_, err := r.db.Exec(ctx, `
		INSERT INTO sessions (id, user_name, scenario_id, state, current_round, preparation, score_dimensions, flags, achieved_increase_pct, volume_retained_pct)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, session.ID, session.UserName, session.ScenarioID, session.State, session.CurrentRound, prepJSON, scoresJSON, session.Flags, session.AchievedIncreasePct, session.VolumeRetainedPct)
	return err
}

func (r *GameRepository) GetSession(ctx context.Context, id string) (models.Session, error) {
	var session models.Session
	var prepBytes []byte
	var scoresBytes []byte
	err := r.db.QueryRow(ctx, `
		SELECT id, user_name, scenario_id, state, current_round, preparation, score_dimensions, flags, achieved_increase_pct, volume_retained_pct, created_at, updated_at
		FROM sessions WHERE id=$1
	`, id).Scan(&session.ID, &session.UserName, &session.ScenarioID, &session.State, &session.CurrentRound, &prepBytes, &scoresBytes, &session.Flags, &session.AchievedIncreasePct, &session.VolumeRetainedPct, &session.CreatedAt, &session.UpdatedAt)
	if err != nil {
		return session, err
	}
	if len(prepBytes) > 0 && string(prepBytes) != "null" {
		var prep models.PreparationSubmission
		if err := json.Unmarshal(prepBytes, &prep); err != nil {
			return session, err
		}
		session.Preparation = &prep
	}
	if len(scoresBytes) > 0 {
		if err := json.Unmarshal(scoresBytes, &session.DimensionScores); err != nil {
			return session, err
		}
	}
	return session, nil
}

func (r *GameRepository) UpdateSession(ctx context.Context, session models.Session) error {
	prepJSON, _ := json.Marshal(session.Preparation)
	scoresJSON, _ := json.Marshal(session.DimensionScores)
	_, err := r.db.Exec(ctx, `
		UPDATE sessions
		SET state=$2, current_round=$3, preparation=$4, score_dimensions=$5, flags=$6, achieved_increase_pct=$7, volume_retained_pct=$8, updated_at=now()
		WHERE id=$1
	`, session.ID, session.State, session.CurrentRound, prepJSON, scoresJSON, session.Flags, session.AchievedIncreasePct, session.VolumeRetainedPct)
	return err
}

func (r *GameRepository) InsertTurn(ctx context.Context, sessionID string, roundIndex int, req models.TurnRequest, response models.TurnResponse) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO turns (id, session_id, round_index, decision_type, choice_id, free_text, customer_message, market_event, score_delta, flags)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, response.TurnID, sessionID, roundIndex, req.DecisionType, req.ChoiceID, req.FreeText, response.CustomerMessage, response.MarketEvent, response.ScoreDelta, response.Flags)
	return err
}

func (r *GameRepository) ListTurns(ctx context.Context, sessionID string) ([]models.TurnHistoryRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, round_index, choice_id, free_text, customer_message, market_event, score_delta, flags, created_at
		FROM turns WHERE session_id=$1 ORDER BY created_at ASC
	`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	turns := []models.TurnHistoryRecord{}
	for rows.Next() {
		var turn models.TurnHistoryRecord
		if err := rows.Scan(&turn.ID, &turn.RoundIndex, &turn.ChoiceID, &turn.FreeText, &turn.CustomerMessage, &turn.MarketEvent, &turn.ScoreDelta, &turn.Flags, &turn.CreatedAt); err != nil {
			return nil, err
		}
		turns = append(turns, turn)
	}
	return turns, rows.Err()
}

func (r *GameRepository) SaveScorecard(ctx context.Context, scorecard models.Scorecard) error {
	payload, _ := json.Marshal(scorecard)
	_, err := r.db.Exec(ctx, `
		INSERT INTO scorecards (session_id, scenario_id, scorecard)
		VALUES ($1,$2,$3)
		ON CONFLICT (session_id) DO UPDATE SET scorecard=EXCLUDED.scorecard, created_at=now()
	`, scorecard.SessionID, scorecard.ScenarioID, payload)
	return err
}

func (r *GameRepository) GetScorecard(ctx context.Context, sessionID string) (models.Scorecard, error) {
	var payload []byte
	err := r.db.QueryRow(ctx, `SELECT scorecard FROM scorecards WHERE session_id=$1`, sessionID).Scan(&payload)
	if err != nil {
		return models.Scorecard{}, err
	}
	var scorecard models.Scorecard
	err = json.Unmarshal(payload, &scorecard)
	return scorecard, err
}

func (r *GameRepository) DashboardSummary(ctx context.Context) (models.DashboardSummary, error) {
	rows, err := r.db.Query(ctx, `SELECT scorecard FROM scorecards`)
	if err != nil {
		return models.DashboardSummary{}, err
	}
	defer rows.Close()
	scorecards := []models.Scorecard{}
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return models.DashboardSummary{}, err
		}
		var scorecard models.Scorecard
		if err := json.Unmarshal(payload, &scorecard); err != nil {
			return models.DashboardSummary{}, err
		}
		scorecards = append(scorecards, scorecard)
	}
	summary := models.DashboardSummary{
		CompletedSessions:   len(scorecards),
		ScoreByDimension:    []models.DimensionScore{},
		CommonWeaknesses:    []string{},
		ImprovementOutcomes: []string{},
		LevelCompletion:     map[int]int{},
	}
	if len(scorecards) == 0 {
		return summary, nil
	}
	total := 0
	dimTotals := map[string]models.DimensionScore{}
	weaknesses := map[string]int{}
	for _, scorecard := range scorecards {
		total += scorecard.TotalScore
		for _, dimension := range scorecard.Dimensions {
			existing := dimTotals[dimension.Key]
			existing.Key = dimension.Key
			existing.Label = dimension.Label
			existing.MaxScore = dimension.MaxScore
			existing.Score += dimension.Score
			dimTotals[dimension.Key] = existing
			if dimension.Score < dimension.MaxScore*6/10 {
				weaknesses[dimension.Label]++
			}
		}
	}
	summary.AverageScore = float64(total) / float64(len(scorecards))
	for _, dimension := range sortedDimensions(dimTotals) {
		dimension.Score = int(float64(dimension.Score) / float64(len(scorecards)))
		summary.ScoreByDimension = append(summary.ScoreByDimension, dimension)
	}
	for _, weakness := range sortedWeaknesses(weaknesses) {
		summary.CommonWeaknesses = append(summary.CommonWeaknesses, weakness)
	}
	summary.ImprovementOutcomes = dashboardImprovementOutcomes(summary.ScoreByDimension)
	return summary, rows.Err()
}

func sortedDimensions(dimTotals map[string]models.DimensionScore) []models.DimensionScore {
	dimensions := make([]models.DimensionScore, 0, len(dimTotals))
	for _, dimension := range dimTotals {
		dimensions = append(dimensions, dimension)
	}
	sort.Slice(dimensions, func(i, j int) bool {
		return dimensions[i].Key < dimensions[j].Key
	})
	return dimensions
}

func sortedWeaknesses(weaknesses map[string]int) []string {
	values := make([]string, 0, len(weaknesses))
	for weakness := range weaknesses {
		values = append(values, weakness)
	}
	sort.Slice(values, func(i, j int) bool {
		if weaknesses[values[i]] == weaknesses[values[j]] {
			return values[i] < values[j]
		}
		return weaknesses[values[i]] > weaknesses[values[j]]
	})
	return values
}

func dashboardImprovementOutcomes(dimensions []models.DimensionScore) []string {
	dimensionOrder := append([]models.DimensionScore{}, dimensions...)
	sort.SliceStable(dimensionOrder, func(i, j int) bool {
		left := float64(dimensionOrder[i].Score) / float64(dimensionOrder[i].MaxScore)
		right := float64(dimensionOrder[j].Score) / float64(dimensionOrder[j].MaxScore)
		if left == right {
			return dimensionOrder[i].Label < dimensionOrder[j].Label
		}
		return left < right
	})
	bulletsByKey := map[string]string{
		"preparation":             "Prepare the negotiation before entering the room: objective, value proof, competitor signal, concession logic, and close plan.",
		"target_walkaway":         "Define target, minimum, and walk-away point before customer pressure starts.",
		"value_first":             "Open price discussions through application value, risk reduction, validation history, and customer impact.",
		"price_integrity":         "Protect the announced increase and accept volume loss when business is structurally weak or unprofitable.",
		"structured_concession":   "Make every concession conditional on measurable counter-value such as contract term, volume commitment, payment terms, or complexity reduction.",
		"competitor_verification": "Validate competitor claims before reacting: actual execution, approval status, known weakness, and intelligence reliability.",
		"customer_prioritization": "Prioritize high-value applications and strategic accounts by commercial logic, not by noise or historical relationship.",
		"kam_ownership":           "Keep KAM authority visible; use internal alignment without letting the customer see escalation as a discount path.",
		"project_governance":      "Separate running-business price correction from project governance and tie technical resources to clear business value.",
		"close_documentation":     "Close every deviation with exact condition, owner, date, next step, and documentation.",
	}
	outcomes := []string{}
	seen := map[string]bool{}
	for _, dimension := range dimensionOrder {
		bullet := bulletsByKey[dimension.Key]
		if bullet == "" || seen[bullet] {
			continue
		}
		seen[bullet] = true
		outcomes = append(outcomes, bullet)
	}
	return outcomes
}

const scenarioSelectSQL = `
	SELECT id, level, title, focus, difficulty, material, customer, competitor,
		announced_increase_pct, target_increase_pct, minimum_increase_pct, walk_away_condition, details, rounds
	FROM scenarios`

type scenarioScanner interface {
	Scan(dest ...any) error
}

func scanScenario(scanner scenarioScanner) (models.Scenario, error) {
	var scenario models.Scenario
	var materialBytes, customerBytes, competitorBytes, detailsBytes, roundsBytes []byte
	err := scanner.Scan(
		&scenario.ID,
		&scenario.Level,
		&scenario.Title,
		&scenario.Focus,
		&scenario.Difficulty,
		&materialBytes,
		&customerBytes,
		&competitorBytes,
		&scenario.AnnouncedIncreasePct,
		&scenario.TargetIncreasePct,
		&scenario.MinimumIncreasePct,
		&scenario.WalkAwayCondition,
		&detailsBytes,
		&roundsBytes,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return scenario, fmt.Errorf("scenario not found")
		}
		return scenario, err
	}
	for _, item := range []struct {
		payload []byte
		target  any
	}{
		{materialBytes, &scenario.Material},
		{customerBytes, &scenario.Customer},
		{competitorBytes, &scenario.Competitor},
		{detailsBytes, &scenario.Details},
		{roundsBytes, &scenario.Rounds},
	} {
		if err := json.Unmarshal(item.payload, item.target); err != nil {
			return scenario, err
		}
	}
	return scenario, nil
}

func NewSession(userName, scenarioID string, scores map[string]int) models.Session {
	now := time.Now()
	return models.Session{
		UserName:            userName,
		ScenarioID:          scenarioID,
		State:               "preparation",
		CurrentRound:        0,
		DimensionScores:     scores,
		Flags:               []string{},
		AchievedIncreasePct: 0,
		VolumeRetainedPct:   100,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
}
