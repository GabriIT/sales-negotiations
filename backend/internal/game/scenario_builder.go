package game

import "price-negotiation-app/backend/internal/models"

func ScenarioLevelUnlocked(level int) bool {
	return level <= 6
}

func ScenarioHasRounds(scenario models.Scenario) bool {
	return len(scenario.Rounds) > 0
}
