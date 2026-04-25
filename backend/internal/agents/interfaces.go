package agents

import "price-negotiation-app/backend/internal/models"

type CustomerPurchasingAgent interface {
	MessageForRound(scenario models.Scenario, round int) (string, string, float64, string)
}

type CompetitorMarketAgent interface {
	EventForRound(scenario models.Scenario, round int) string
}

type ValuePropositionAgent interface {
	ProofPoints(scenario models.Scenario) []string
}

type CoachAgent interface {
	BetterAnswer(scenario models.Scenario) string
}

type LLMProvider interface {
	Enhance(kind string, source string) (string, error)
}
