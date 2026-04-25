package game

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"price-negotiation-app/backend/internal/agents"
	"price-negotiation-app/backend/internal/models"
	"price-negotiation-app/backend/internal/repository"
	"price-negotiation-app/backend/internal/scoring"
)

type Engine struct {
	repo               *repository.GameRepository
	freeTextClassifier agents.FreeTextClassifier
}

func NewEngine(repo *repository.GameRepository, classifiers ...agents.FreeTextClassifier) *Engine {
	var classifier agents.FreeTextClassifier = agents.DeterministicProvider{}
	if len(classifiers) > 0 && classifiers[0] != nil {
		classifier = classifiers[0]
	}
	return &Engine{repo: repo, freeTextClassifier: classifier}
}

func (e *Engine) CreateSession(ctx context.Context, req models.CreateSessionRequest) (models.SessionStateResponse, error) {
	if strings.TrimSpace(req.UserName) == "" {
		req.UserName = "Demo KAM"
	}
	scenario, err := e.repo.GetScenario(ctx, req.ScenarioID)
	if err != nil {
		return models.SessionStateResponse{}, err
	}
	session := repository.NewSession(req.UserName, scenario.ID, scoring.InitialScores())
	session.ID = uuid.NewString()
	if err := e.repo.CreateSession(ctx, session); err != nil {
		return models.SessionStateResponse{}, err
	}
	return e.BuildStateResponse(ctx, session.ID)
}

func (e *Engine) SubmitPreparation(ctx context.Context, sessionID string, prep models.PreparationSubmission) (models.SessionStateResponse, error) {
	session, scenario, err := e.sessionAndScenario(ctx, sessionID)
	if err != nil {
		return models.SessionStateResponse{}, err
	}
	if session.State != "preparation" {
		return models.SessionStateResponse{}, errors.New("preparation can only be submitted before negotiation starts")
	}
	impact, flags := scoring.ScorePreparation(scenario, prep)
	scoring.ApplyImpact(session.DimensionScores, impact)
	session.Flags = append(session.Flags, flags...)
	session.Preparation = &prep
	session.State = "in_progress"
	if err := e.repo.UpdateSession(ctx, session); err != nil {
		return models.SessionStateResponse{}, err
	}
	return e.BuildStateResponse(ctx, sessionID)
}

func (e *Engine) SubmitTurn(ctx context.Context, sessionID string, req models.TurnRequest) (models.TurnResponse, error) {
	session, scenario, err := e.sessionAndScenario(ctx, sessionID)
	if err != nil {
		return models.TurnResponse{}, err
	}
	if session.State != "in_progress" {
		return models.TurnResponse{}, errors.New("session is not in progress")
	}
	roundIndex := session.CurrentRound
	var impact models.ScoreImpact
	var flags []string
	achieved := 0.0
	volume := session.VolumeRetainedPct
	ends := false
	if req.DecisionType == "free_text" || req.ChoiceID == "" {
		impact, flags, achieved, volume = e.classifyFreeText(ctx, scenario, roundIndex, req.FreeText)
	} else {
		choice, ok := findChoice(scenario, roundIndex, req.ChoiceID)
		if !ok {
			return models.TurnResponse{}, fmt.Errorf("choice %q not found", req.ChoiceID)
		}
		impact = choice.ScoreImpact
		flags = choice.Flags
		if choice.AchievedIncreasePct != nil {
			achieved = *choice.AchievedIncreasePct
		}
		if choice.VolumeRetainedPct != nil {
			volume = *choice.VolumeRetainedPct
		}
		ends = choice.EndsSession
	}
	scoreDelta := scoring.ApplyImpact(session.DimensionScores, impact)
	if achieved > 0 {
		session.AchievedIncreasePct = achieved
	}
	if volume > 0 {
		session.VolumeRetainedPct = volume
	}
	session.Flags = append(session.Flags, flags...)
	session.CurrentRound++
	if ends || session.CurrentRound >= len(scenario.Rounds) {
		session.State = "ready_to_close"
	}
	if err := e.repo.UpdateSession(ctx, session); err != nil {
		return models.TurnResponse{}, err
	}
	response := models.TurnResponse{
		TurnID:          uuid.NewString(),
		ScoreDelta:      scoreDelta,
		Flags:           flags,
		SessionState:    session.State,
		CurrentRound:    session.CurrentRound,
		CustomerMessage: nextMessage(scenario, session.CurrentRound),
		MarketEvent:     nextMarketEvent(scenario, session.CurrentRound),
		NextChoices:     nextChoices(scenario, session.CurrentRound),
	}
	if err := e.repo.InsertTurn(ctx, session.ID, roundIndex, req, response); err != nil {
		return models.TurnResponse{}, err
	}
	return response, nil
}

func (e *Engine) classifyFreeText(ctx context.Context, scenario models.Scenario, roundIndex int, answer string) (models.ScoreImpact, []string, float64, float64) {
	round := models.NegotiationRound{}
	if roundIndex >= 0 && roundIndex < len(scenario.Rounds) {
		round = scenario.Rounds[roundIndex]
	}
	assessment, err := e.freeTextClassifier.ClassifyFreeText(ctx, scenario, round, answer)
	if err != nil {
		impact, flags, achieved, volume := scoring.ClassifyFreeTextWithScenario(scenario, answer)
		flags = append(flags, "free_text_llm_fallback")
		return impact, flags, achieved, volume
	}
	return scoring.ScoreFreeTextAssessment(scenario, assessment, "ollama")
}

func (e *Engine) CloseSession(ctx context.Context, sessionID string) (models.Scorecard, error) {
	session, scenario, err := e.sessionAndScenario(ctx, sessionID)
	if err != nil {
		return models.Scorecard{}, err
	}
	if session.State != "closed" {
		e.applyOutcomeRules(&session, scenario)
		session.State = "closed"
		if err := e.repo.UpdateSession(ctx, session); err != nil {
			return models.Scorecard{}, err
		}
	}
	scorecard := scoring.BuildScorecard(session, scenario)
	if err := e.repo.SaveScorecard(ctx, scorecard); err != nil {
		return models.Scorecard{}, err
	}
	return scorecard, nil
}

func (e *Engine) BuildStateResponse(ctx context.Context, sessionID string) (models.SessionStateResponse, error) {
	session, scenario, err := e.sessionAndScenario(ctx, sessionID)
	if err != nil {
		return models.SessionStateResponse{}, err
	}
	turns, err := e.repo.ListTurns(ctx, sessionID)
	if err != nil {
		return models.SessionStateResponse{}, err
	}
	return models.SessionStateResponse{
		Session:        session,
		Scenario:       scenario,
		CurrentMessage: nextMessage(scenario, session.CurrentRound),
		MarketEvent:    nextMarketEvent(scenario, session.CurrentRound),
		Choices:        nextChoices(scenario, session.CurrentRound),
		Turns:          turns,
	}, nil
}

func (e *Engine) applyOutcomeRules(session *models.Session, scenario models.Scenario) {
	if session.AchievedIncreasePct >= scenario.TargetIncreasePct {
		scoring.ApplyImpact(session.DimensionScores, models.ScoreImpact{scoring.PriceIntegrity: 6, scoring.CloseDocumentation: 4})
		session.Flags = append(session.Flags, "target_achieved")
		return
	}
	if session.AchievedIncreasePct >= scenario.MinimumIncreasePct && contains(session.Flags, "counter_value_required") {
		scoring.ApplyImpact(session.DimensionScores, models.ScoreImpact{scoring.PriceIntegrity: 4, scoring.StructuredConcession: 2, scoring.CloseDocumentation: 3})
		session.Flags = append(session.Flags, "minimum_with_counter_value")
		return
	}
	scoring.ApplyImpact(session.DimensionScores, models.ScoreImpact{scoring.PriceIntegrity: -8, scoring.CloseDocumentation: 1})
	session.Flags = append(session.Flags, "below_minimum_result")
}

func (e *Engine) sessionAndScenario(ctx context.Context, sessionID string) (models.Session, models.Scenario, error) {
	session, err := e.repo.GetSession(ctx, sessionID)
	if err != nil {
		return models.Session{}, models.Scenario{}, err
	}
	scenario, err := e.repo.GetScenario(ctx, session.ScenarioID)
	if err != nil {
		return models.Session{}, models.Scenario{}, err
	}
	return session, scenario, nil
}

func findChoice(scenario models.Scenario, roundIndex int, choiceID string) (models.DecisionChoice, bool) {
	if roundIndex < 0 || roundIndex >= len(scenario.Rounds) {
		return models.DecisionChoice{}, false
	}
	for _, choice := range scenario.Rounds[roundIndex].Choices {
		if choice.ID == choiceID {
			return choice, true
		}
	}
	return models.DecisionChoice{}, false
}

func nextMessage(scenario models.Scenario, roundIndex int) string {
	if roundIndex >= 0 && roundIndex < len(scenario.Rounds) {
		return scenario.Rounds[roundIndex].CustomerMessage
	}
	return "Negotiation rounds are complete. Close the session to receive the scorecard."
}

func nextMarketEvent(scenario models.Scenario, roundIndex int) string {
	if roundIndex >= 0 && roundIndex < len(scenario.Rounds) {
		return scenario.Rounds[roundIndex].MarketEvent
	}
	return ""
}

func nextChoices(scenario models.Scenario, roundIndex int) []models.DecisionChoice {
	if roundIndex >= 0 && roundIndex < len(scenario.Rounds) {
		return scenario.Rounds[roundIndex].Choices
	}
	return []models.DecisionChoice{}
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}
