package agents

import "price-negotiation-app/backend/internal/models"

type DeterministicValuePropositionAgent struct{}

func (DeterministicValuePropositionAgent) ProofPoints(scenario models.Scenario) []string {
	if len(scenario.Details.ValueProofPoints) > 0 {
		return scenario.Details.ValueProofPoints
	}
	return []string{
		scenario.Material.TypicalValueStory,
		scenario.Customer.EMSDesignContribution,
		"validated application knowledge and supply reliability",
	}
}
