package game

import "price-negotiation-app/backend/internal/models"

func ChoiceEndsSession(choice models.DecisionChoice) bool {
	return choice.EndsSession
}
