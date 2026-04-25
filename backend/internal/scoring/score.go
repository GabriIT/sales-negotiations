package scoring

import (
	"math"
	"strings"

	"price-negotiation-app/backend/internal/models"
)

const (
	PreparationDiscipline  = "preparation"
	TargetWalkAway         = "target_walkaway"
	ValueFirst             = "value_first"
	PriceIntegrity         = "price_integrity"
	StructuredConcession   = "structured_concession"
	CompetitorVerification = "competitor_verification"
	CustomerPrioritization = "customer_prioritization"
	KAMOwnership           = "kam_ownership"
	ProjectGovernance      = "project_governance"
	CloseDocumentation     = "close_documentation"
)

var Dimensions = []models.DimensionScore{
	{Key: PreparationDiscipline, Label: "Preparation discipline", MaxScore: 10},
	{Key: TargetWalkAway, Label: "Target/minimum/walk-away clarity", MaxScore: 10},
	{Key: ValueFirst, Label: "Value-first communication", MaxScore: 12},
	{Key: PriceIntegrity, Label: "Price integrity", MaxScore: 14},
	{Key: StructuredConcession, Label: "Structured concession logic", MaxScore: 12},
	{Key: CompetitorVerification, Label: "Competitor-claim verification", MaxScore: 8},
	{Key: CustomerPrioritization, Label: "Customer prioritization", MaxScore: 8},
	{Key: KAMOwnership, Label: "KAM ownership and escalation discipline", MaxScore: 8},
	{Key: ProjectGovernance, Label: "Project/resource governance", MaxScore: 8},
	{Key: CloseDocumentation, Label: "Close quality and documentation", MaxScore: 10},
}

func InitialScores() map[string]int {
	scores := map[string]int{}
	for _, dimension := range Dimensions {
		scores[dimension.Key] = 0
	}
	return scores
}

func ApplyImpact(scores map[string]int, impact models.ScoreImpact) int {
	totalDelta := 0
	for key, delta := range impact {
		if !hasDimension(key) {
			continue
		}
		before := scores[key]
		after := clamp(before+delta, 0, maxFor(key))
		scores[key] = after
		totalDelta += after - before
	}
	return totalDelta
}

func ScorePreparation(scenario models.Scenario, prep models.PreparationSubmission) (models.ScoreImpact, []string) {
	impact := models.ScoreImpact{}
	flags := []string{}
	if prep.TargetIncreasePct >= scenario.TargetIncreasePct-0.1 {
		impact[PreparationDiscipline] += 4
		impact[TargetWalkAway] += 4
		flags = append(flags, "target_defined")
	}
	if prep.MinimumIncreasePct > 0 && prep.MinimumIncreasePct <= prep.TargetIncreasePct && prep.MinimumIncreasePct >= scenario.MinimumIncreasePct-0.5 {
		impact[TargetWalkAway] += 3
		flags = append(flags, "minimum_defined")
	}
	if strings.TrimSpace(prep.WalkAwayCondition) != "" {
		impact[TargetWalkAway] += 3
		flags = append(flags, "walkaway_defined")
	}
	if len(prep.SelectedValueDrivers) >= 2 {
		impact[PreparationDiscipline] += 3
		impact[ValueFirst] += 3
		flags = append(flags, "value_drivers_prepared")
	}
	if prep.CompetitorIntelChecked {
		impact[PreparationDiscipline] += 2
		impact[CompetitorVerification] += 4
		flags = append(flags, "competitor_intel_checked")
	}
	if mentionsCounterValue(prep.PlannedConcession) {
		impact[StructuredConcession] += 4
		flags = append(flags, "concession_logic_prepared")
	}
	if strings.TrimSpace(prep.MeetingObjective) != "" {
		impact[CloseDocumentation] += 2
	}
	return impact, flags
}

func ClassifyFreeText(text string) (models.ScoreImpact, []string, float64, float64) {
	return ScoreFreeTextAssessment(models.Scenario{TargetIncreasePct: 5.5}, KeywordFreeTextAssessment(text), "keyword")
}

func ClassifyFreeTextWithScenario(scenario models.Scenario, text string) (models.ScoreImpact, []string, float64, float64) {
	return ScoreFreeTextAssessment(scenario, KeywordFreeTextAssessment(text), "keyword")
}

func KeywordFreeTextAssessment(text string) models.FreeTextAssessment {
	lower := strings.ToLower(text)
	return models.FreeTextAssessment{
		ValueFramed:              strings.Contains(lower, "value") || strings.Contains(lower, "application") || strings.Contains(lower, "risk"),
		CompetitorClaimValidated: strings.Contains(lower, "verify") || strings.Contains(lower, "validate") || strings.Contains(lower, "technical approval"),
		CounterValueRequired:     mentionsCounterValue(lower),
		EscalationTrapFailed:     strings.Contains(lower, "manager") || strings.Contains(lower, "escalat"),
		UnilateralConcession:     strings.Contains(lower, "freeze") || strings.Contains(lower, "discount") || strings.Contains(lower, "last year"),
		PriceIncreaseProtected:   strings.Contains(lower, "target") || strings.Contains(lower, "announced") || strings.Contains(lower, "increase"),
		CustomerPrioritized:      strings.Contains(lower, "segment") || strings.Contains(lower, "critical volume") || strings.Contains(lower, "high-value"),
		ProjectSeparated:         strings.Contains(lower, "separate") || strings.Contains(lower, "milestone") || strings.Contains(lower, "project governance"),
		CloseDocumented:          strings.Contains(lower, "next step") || strings.Contains(lower, "date") || strings.Contains(lower, "document"),
		Confidence:               0.45,
		Rationale:                "Keyword fallback assessment.",
	}
}

func ScoreFreeTextAssessment(scenario models.Scenario, assessment models.FreeTextAssessment, source string) (models.ScoreImpact, []string, float64, float64) {
	impact := models.ScoreImpact{}
	flags := []string{"free_text_classified", "free_text_source_" + source}
	achieved := 0.0
	volume := 88.0
	if assessment.CompetitorClaimValidated {
		impact[CompetitorVerification] += 4
		flags = append(flags, "competitor_claim_validated")
	}
	if assessment.ValueFramed {
		impact[ValueFirst] += 4
		flags = append(flags, "value_framed")
	}
	if assessment.CounterValueRequired {
		impact[StructuredConcession] += 4
		flags = append(flags, "counter_value_required")
	}
	if assessment.EscalationTrapFailed {
		impact[KAMOwnership] -= 6
		flags = append(flags, "escalation_trap_failed")
	}
	if assessment.UnilateralConcession {
		impact[PriceIntegrity] -= 8
		impact[StructuredConcession] -= 6
		flags = append(flags, "unilateral_concession")
	}
	if assessment.PriceIncreaseProtected {
		impact[PriceIntegrity] += 5
		achieved = scenario.TargetIncreasePct
	}
	if assessment.CustomerPrioritized {
		impact[CustomerPrioritization] += 4
		flags = append(flags, "customer_prioritized")
	}
	if assessment.ProjectSeparated {
		impact[ProjectGovernance] += 5
		impact[ValueFirst] += 2
		flags = append(flags, "project_separated")
	}
	if assessment.CloseDocumented {
		impact[CloseDocumentation] += 4
		flags = append(flags, "close_documented")
	}
	return impact, flags, achieved, volume
}

func BuildScorecard(session models.Session, scenario models.Scenario) models.Scorecard {
	dimensions := make([]models.DimensionScore, 0, len(Dimensions))
	total := 0
	for _, dimension := range Dimensions {
		score := clamp(session.DimensionScores[dimension.Key], 0, dimension.MaxScore)
		dimension.Score = score
		dimensions = append(dimensions, dimension)
		total += score
	}
	achieved := session.AchievedIncreasePct
	if achieved == 0 {
		achieved = math.Max(0, scenario.MinimumIncreasePct-1)
	}
	volumeRetained := session.VolumeRetainedPct
	if volumeRetained == 0 {
		volumeRetained = 80
	}
	annualKg := scenario.Customer.AnnualVolumeTons * 1000
	valuePreserved := annualKg * scenario.Customer.CurrentPriceEurKg * achieved / 100 * volumeRetained / 100
	marginImpact := valuePreserved * scenario.Customer.GrossMarginPct / 100
	flags := unique(session.Flags)
	return models.Scorecard{
		SessionID:                   session.ID,
		ScenarioID:                  scenario.ID,
		TotalScore:                  total,
		Grade:                       grade(total),
		Dimensions:                  dimensions,
		AchievedIncreasePct:         round1(achieved),
		DeltaVsTargetPct:            round1(achieved - scenario.TargetIncreasePct),
		AnnualValuePreservedEUR:     round0(valuePreserved),
		EstimatedMarginImpactEUR:    round0(marginImpact),
		VolumeRetainedPct:           round1(volumeRetained),
		ProfitableVolumeRetainedPct: round1(volumeRetained * profitabilityFactor(total)),
		StrategicRelationshipRisk:   relationshipRisk(total, flags),
		FutureProjectRisk:           projectRisk(total, scenario, flags),
		Summary:                     summary(total),
		ImprovementBullets:          GenerateImprovements(session.DimensionScores, flags),
		BetterAnswer:                BetterAnswer(scenario),
		NextRecommendedLevel:        nextLevel(total, scenario.Level),
		Flags:                       flags,
	}
}

func GenerateImprovements(scores map[string]int, flags []string) []string {
	return []string{
		"Define your target, minimum, and walk-away before the meeting; weak preparation quickly transfers control to the purchaser.",
		"Enter the negotiation with a written minimum position and a clear condition for walking away from unprofitable volume.",
		"Move the discussion from price to application value before considering any exception.",
		"Protect price integrity first; do not concede because of pressure, urgency, relationship language, or fear of short-term volume loss.",
		"Link every concession to measurable counter-value such as volume commitment, longer contract, payment terms, or reduced complexity.",
		"Validate competitor claims against announcement level, actual execution, technical approval, and intelligence reliability before reacting.",
		"Prioritize high-value applications and strategic customers by commercial logic, not by customer noise or historical relationship.",
		"Keep KAM authority visible; internal alignment is acceptable, but the customer must not learn that escalation improves conditions.",
		"Separate running-business price correction from project governance and allocate technical resources only where business logic is clear.",
		"Close with a precise next step, owner, date, and documentation of any deviation from the announced increase.",
	}
}

func BetterAnswer(scenario models.Scenario) string {
	if scenario.Level == 4 {
		return "We should not mix the running-business price correction with the new project. The current business price must reflect value already delivered; for the project, I propose a milestone review linked to technical value and expected annual volume."
	}
	if scenario.Level == 6 {
		return "I own the commercial proposal and will align internally without changing the customer interface. Escalation is not a path to different conditions; let us decide based on value, approval risk, and measurable commitments."
	}
	return "Before discussing exceptions, I want to align on application value and verify the competitor claim. Our announced increase reflects delivered value, supply reliability, and technical risk reduction; any deviation must be linked to measurable counter-value."
}

func maxFor(key string) int {
	for _, dimension := range Dimensions {
		if dimension.Key == key {
			return dimension.MaxScore
		}
	}
	return 0
}

func hasDimension(key string) bool { return maxFor(key) > 0 }

func mentionsCounterValue(text string) bool {
	lower := strings.ToLower(text)
	terms := []string{"commitment", "contract", "volume", "payment", "complexity", "counter-value", "counter value", "term"}
	for _, term := range terms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func grade(score int) string {
	switch {
	case score >= 85:
		return "A"
	case score >= 70:
		return "B"
	case score >= 55:
		return "C"
	default:
		return "D"
	}
}

func summary(score int) string {
	if score >= 85 {
		return "Strong price-integrity behavior with disciplined value framing and controlled concessions."
	}
	if score >= 70 {
		return "Good commercial discipline with a few gaps in closing, verification, or concession structure."
	}
	if score >= 55 {
		return "Mixed execution; the customer gained leverage in parts of the negotiation."
	}
	return "Price integrity was not protected consistently; rebuild preparation, authority, and concession discipline."
}

func relationshipRisk(score int, flags []string) string {
	if contains(flags, "unilateral_concession") {
		return "high future price-pressure risk"
	}
	if score >= 75 {
		return "controlled"
	}
	return "moderate"
}

func projectRisk(score int, scenario models.Scenario, flags []string) string {
	if !scenario.Customer.ActiveProjectRisk {
		return "limited"
	}
	if contains(flags, "project_hostage_accepted") {
		return "high"
	}
	if score >= 75 {
		return "managed through governance"
	}
	return "moderate"
}

func nextLevel(score int, current int) int {
	if score >= 70 && current < 6 {
		return current + 1
	}
	return current
}

func profitabilityFactor(score int) float64 {
	if score >= 75 {
		return 0.95
	}
	if score >= 55 {
		return 0.8
	}
	return 0.55
}

func unique(values []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func round0(value float64) float64 { return math.Round(value) }
func round1(value float64) float64 { return math.Round(value*10) / 10 }
