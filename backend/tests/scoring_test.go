package tests

import (
	"testing"

	"price-negotiation-app/backend/internal/models"
	"price-negotiation-app/backend/internal/scoring"
)

func TestPreparationScoring(t *testing.T) {
	scenario := models.Scenario{TargetIncreasePct: 8, MinimumIncreasePct: 6}
	prep := models.PreparationSubmission{
		TargetIncreasePct:      8,
		MinimumIncreasePct:     6,
		WalkAwayCondition:      "Below 6% without measurable counter-value",
		SelectedValueDrivers:   []string{"validation history", "risk reduction"},
		CompetitorIntelChecked: true,
		PlannedConcession:      "Only against 12-month volume commitment",
		MeetingObjective:       "Close with date and owner",
	}
	impact, flags := scoring.ScorePreparation(scenario, prep)
	scores := scoring.InitialScores()
	scoring.ApplyImpact(scores, impact)
	if scores[scoring.TargetWalkAway] != 10 {
		t.Fatalf("expected full target/walk-away score, got %d", scores[scoring.TargetWalkAway])
	}
	if scores[scoring.CompetitorVerification] == 0 {
		t.Fatal("expected competitor verification preparation points")
	}
	if len(flags) < 4 {
		t.Fatalf("expected preparation flags, got %v", flags)
	}
}

func TestConcessionWithoutCounterValueIsPenalized(t *testing.T) {
	scores := scoring.InitialScores()
	delta := scoring.ApplyImpact(scores, models.ScoreImpact{
		scoring.PriceIntegrity:       -10,
		scoring.StructuredConcession: -12,
	})
	if delta != 0 {
		t.Fatalf("scores should clamp at zero from negative starting point, got delta %d", delta)
	}
	if scores[scoring.PriceIntegrity] != 0 || scores[scoring.StructuredConcession] != 0 {
		t.Fatalf("negative scores must clamp to zero: %#v", scores)
	}
}

func TestCompetitorVerificationFreeText(t *testing.T) {
	impact, flags, achieved, _ := scoring.ClassifyFreeText("Before any discount I will verify technical approval and reframe the application value behind the increase.")
	scores := scoring.InitialScores()
	scoring.ApplyImpact(scores, impact)
	if scores[scoring.CompetitorVerification] == 0 {
		t.Fatal("expected competitor verification score")
	}
	if scores[scoring.ValueFirst] == 0 {
		t.Fatal("expected value-first score")
	}
	if achieved == 0 {
		t.Fatal("expected achieved increase classification")
	}
	if !hasFlag(flags, "competitor_claim_validated") {
		t.Fatalf("expected competitor validation flag, got %v", flags)
	}
}

func TestEscalationTrapFreeText(t *testing.T) {
	impact, flags, _, _ := scoring.ClassifyFreeText("Let me ask my manager and escalate for better conditions.")
	scores := map[string]int{scoring.KAMOwnership: 8}
	scoring.ApplyImpact(scores, impact)
	if scores[scoring.KAMOwnership] >= 8 {
		t.Fatalf("expected KAM ownership penalty, got %d", scores[scoring.KAMOwnership])
	}
	if !hasFlag(flags, "escalation_trap_failed") {
		t.Fatalf("expected escalation flag, got %v", flags)
	}
}

func TestScorecardHasExactlyTenImprovementBullets(t *testing.T) {
	session := models.Session{
		ID:                  "session_1",
		ScenarioID:          "scenario_1",
		DimensionScores:     scoring.InitialScores(),
		Flags:               []string{},
		AchievedIncreasePct: 6,
		VolumeRetainedPct:   85,
	}
	scenario := models.Scenario{
		ID:                "scenario_1",
		Level:             2,
		TargetIncreasePct: 7,
		Customer: models.Customer{
			AnnualVolumeTons:  100,
			CurrentPriceEurKg: 8,
			GrossMarginPct:    25,
		},
	}
	scorecard := scoring.BuildScorecard(session, scenario)
	if len(scorecard.ImprovementBullets) != 10 {
		t.Fatalf("expected exactly 10 bullets, got %d", len(scorecard.ImprovementBullets))
	}
}

func hasFlag(flags []string, wanted string) bool {
	for _, flag := range flags {
		if flag == wanted {
			return true
		}
	}
	return false
}
