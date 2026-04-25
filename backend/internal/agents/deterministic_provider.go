package agents

import (
	"context"

	"price-negotiation-app/backend/internal/models"
	"price-negotiation-app/backend/internal/scoring"
)

type DeterministicProvider struct{}

func (DeterministicProvider) Enhance(_ string, source string) (string, error) {
	return source, nil
}

func (DeterministicProvider) ClassifyFreeText(_ context.Context, _ models.Scenario, _ models.NegotiationRound, answer string) (models.FreeTextAssessment, error) {
	return scoring.KeywordFreeTextAssessment(answer), nil
}
