package agents

import (
	"price-negotiation-app/backend/internal/models"
	"price-negotiation-app/backend/internal/scoring"
)

type DeterministicCoachAgent struct{}

func (DeterministicCoachAgent) BetterAnswer(scenario models.Scenario) string {
	return scoring.BetterAnswer(scenario)
}
