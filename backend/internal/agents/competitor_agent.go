package agents

import (
	"fmt"

	"price-negotiation-app/backend/internal/models"
)

type DeterministicCompetitorMarketAgent struct{}

func (DeterministicCompetitorMarketAgent) EventForRound(scenario models.Scenario, round int) string {
	if round >= 0 && round < len(scenario.Rounds) && scenario.Rounds[round].MarketEvent != "" {
		return scenario.Rounds[round].MarketEvent
	}
	return fmt.Sprintf("%s announced %.1f%% but observed execution is %.1f%% with %.0f%% intelligence reliability.",
		scenario.Competitor.Name,
		scenario.Competitor.AnnouncedIncreasePct,
		scenario.Competitor.ActualExecutionPct,
		scenario.Competitor.IntelReliability*100,
	)
}
