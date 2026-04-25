package tests

import (
	"testing"

	"price-negotiation-app/backend/internal/game"
	"price-negotiation-app/backend/internal/models"
)

func TestScenarioRoundHelpers(t *testing.T) {
	scenario := models.Scenario{
		Rounds: []models.NegotiationRound{
			{ID: "r1", Choices: []models.DecisionChoice{{ID: "hold_target", EndsSession: true}}},
		},
	}
	if !game.ScenarioHasRounds(scenario) {
		t.Fatal("expected scenario to have rounds")
	}
	if !game.ChoiceEndsSession(scenario.Rounds[0].Choices[0]) {
		t.Fatal("expected choice to end session")
	}
	if !game.ScenarioLevelUnlocked(6) {
		t.Fatal("expected MVP levels through 6 to be unlocked")
	}
}
