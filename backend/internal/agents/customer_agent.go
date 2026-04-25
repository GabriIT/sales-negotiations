package agents

import "price-negotiation-app/backend/internal/models"

type DeterministicCustomerAgent struct{}

func (DeterministicCustomerAgent) MessageForRound(scenario models.Scenario, round int) (string, string, float64, string) {
	if round >= 0 && round < len(scenario.Rounds) {
		current := scenario.Rounds[round]
		return current.CustomerMessage, current.Intent, current.PressureLevel, current.TrapType
	}
	return "We need a clear final position with documented next steps.", "close", 0.4, "close_quality"
}
