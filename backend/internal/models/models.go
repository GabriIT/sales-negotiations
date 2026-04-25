package models

import "time"

type MaterialFamily struct {
	Code                 string  `json:"code"`
	Name                 string  `json:"name"`
	TypicalValueStory    string  `json:"typicalValueStory"`
	AnnouncedIncreasePct float64 `json:"announcedIncreasePct"`
	TargetIncreasePct    float64 `json:"targetIncreasePct"`
}

type Customer struct {
	ID                       string  `json:"id"`
	Name                     string  `json:"name"`
	Segment                  string  `json:"segment"`
	AnnualVolumeTons         float64 `json:"annualVolumeTons"`
	CurrentPriceEurKg        float64 `json:"currentPriceEurKg"`
	GrossMarginPct           float64 `json:"grossMarginPct"`
	StrategicTier            string  `json:"strategicTier"`
	PriceSensitivity         float64 `json:"priceSensitivity"`
	ApprovedAlternative      bool    `json:"approvedAlternative"`
	AlternativeReadiness     float64 `json:"alternativeReadiness"`
	SwitchingCost            string  `json:"switchingCost"`
	EMSDesignContribution    string  `json:"emsDesignContribution"`
	ActiveProjectRisk        bool    `json:"activeProjectRisk"`
	ActiveProjectDescription string  `json:"activeProjectDescription"`
	PurchaserStyle           string  `json:"purchaserStyle"`
	RelationshipStrength     float64 `json:"relationshipStrength"`
	TechnicalDependency      float64 `json:"technicalDependency"`
	DecisionDeadlineDays     int     `json:"decisionDeadlineDays"`
}

type Competitor struct {
	ID                                string  `json:"id"`
	Name                              string  `json:"name"`
	PFAMCode                          string  `json:"pfamCode"`
	AnnouncedIncreasePct              float64 `json:"announcedIncreasePct"`
	ActualExecutionPct                float64 `json:"actualExecutionPct"`
	CompromiseProbability             float64 `json:"compromiseProbability"`
	TechnicalApprovalStatusAtCustomer string  `json:"technicalApprovalStatusAtCustomer"`
	KnownWeakness                     string  `json:"knownWeakness"`
	IntelReliability                  float64 `json:"intelReliability"`
}

type DimensionScore struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	MaxScore int    `json:"maxScore"`
	Score    int    `json:"score"`
}

type ScoreImpact map[string]int

type DecisionChoice struct {
	ID                  string      `json:"id"`
	Label               string      `json:"label"`
	Outcome             string      `json:"outcome"`
	ScoreImpact         ScoreImpact `json:"scoreImpact"`
	Flags               []string    `json:"flags"`
	AchievedIncreasePct *float64    `json:"achievedIncreasePct,omitempty"`
	VolumeRetainedPct   *float64    `json:"volumeRetainedPct,omitempty"`
	EndsSession         bool        `json:"endsSession"`
}

type NegotiationRound struct {
	ID              string           `json:"id"`
	CustomerMessage string           `json:"customerMessage"`
	MarketEvent     string           `json:"marketEvent"`
	Intent          string           `json:"intent"`
	PressureLevel   float64          `json:"pressureLevel"`
	TrapType        string           `json:"trapType"`
	Choices         []DecisionChoice `json:"choices"`
}

type ScenarioDetails struct {
	ValueProofPoints          []string `json:"valueProofPoints"`
	CustomerTraps             []string `json:"customerTraps"`
	CompetitorTraps           []string `json:"competitorTraps"`
	InternalPressure          string   `json:"internalPressure"`
	ActiveProjectImplications string   `json:"activeProjectImplications"`
	RecommendedStrategy       string   `json:"recommendedStrategy"`
	VolumeAtRiskPct           float64  `json:"volumeAtRiskPct"`
	RelationshipRisk          string   `json:"relationshipRisk"`
}

type Scenario struct {
	ID                   string             `json:"id"`
	Level                int                `json:"level"`
	Title                string             `json:"title"`
	Focus                string             `json:"focus"`
	Difficulty           string             `json:"difficulty"`
	Material             MaterialFamily     `json:"material"`
	Customer             Customer           `json:"customer"`
	Competitor           Competitor         `json:"competitor"`
	AnnouncedIncreasePct float64            `json:"announcedIncreasePct"`
	TargetIncreasePct    float64            `json:"targetIncreasePct"`
	MinimumIncreasePct   float64            `json:"minimumIncreasePct"`
	WalkAwayCondition    string             `json:"walkAwayCondition"`
	Details              ScenarioDetails    `json:"details"`
	Rounds               []NegotiationRound `json:"rounds"`
}

type PreparationSubmission struct {
	TargetIncreasePct      float64  `json:"targetIncreasePct"`
	MinimumIncreasePct     float64  `json:"minimumIncreasePct"`
	WalkAwayCondition      string   `json:"walkAwayCondition"`
	SelectedValueDrivers   []string `json:"selectedValueDrivers"`
	CompetitorIntelChecked bool     `json:"competitorIntelChecked"`
	PlannedConcession      string   `json:"plannedConcession"`
	MeetingObjective       string   `json:"meetingObjective"`
}

type CreateSessionRequest struct {
	UserName   string `json:"userName"`
	ScenarioID string `json:"scenarioId"`
}

type Session struct {
	ID                  string                 `json:"id"`
	UserName            string                 `json:"userName"`
	ScenarioID          string                 `json:"scenarioId"`
	State               string                 `json:"state"`
	CurrentRound        int                    `json:"currentRound"`
	Preparation         *PreparationSubmission `json:"preparation,omitempty"`
	DimensionScores     map[string]int         `json:"dimensionScores"`
	Flags               []string               `json:"flags"`
	AchievedIncreasePct float64                `json:"achievedIncreasePct"`
	VolumeRetainedPct   float64                `json:"volumeRetainedPct"`
	CreatedAt           time.Time              `json:"createdAt"`
	UpdatedAt           time.Time              `json:"updatedAt"`
}

type TurnRequest struct {
	DecisionType string `json:"decisionType"`
	ChoiceID     string `json:"choiceId"`
	FreeText     string `json:"freeText"`
}

type FreeTextAssessment struct {
	ValueFramed              bool    `json:"value_framed"`
	CompetitorClaimValidated bool    `json:"competitor_claim_validated"`
	CounterValueRequired     bool    `json:"counter_value_required"`
	EscalationTrapFailed     bool    `json:"escalation_trap_failed"`
	UnilateralConcession     bool    `json:"unilateral_concession"`
	PriceIncreaseProtected   bool    `json:"price_increase_protected"`
	CustomerPrioritized      bool    `json:"customer_prioritized"`
	ProjectSeparated         bool    `json:"project_separated"`
	CloseDocumented          bool    `json:"close_documented"`
	Confidence               float64 `json:"confidence"`
	Rationale                string  `json:"rationale"`
}

type TurnResponse struct {
	TurnID          string           `json:"turnId"`
	CustomerMessage string           `json:"customerMessage"`
	MarketEvent     string           `json:"marketEvent"`
	ScoreDelta      int              `json:"scoreDelta"`
	Flags           []string         `json:"flags"`
	SessionState    string           `json:"sessionState"`
	NextChoices     []DecisionChoice `json:"nextChoices"`
	CurrentRound    int              `json:"currentRound"`
}

type SessionStateResponse struct {
	Session        Session             `json:"session"`
	Scenario       Scenario            `json:"scenario"`
	CurrentMessage string              `json:"currentMessage"`
	MarketEvent    string              `json:"marketEvent"`
	Choices        []DecisionChoice    `json:"choices"`
	Turns          []TurnHistoryRecord `json:"turns"`
}

type TurnHistoryRecord struct {
	ID              string    `json:"id"`
	RoundIndex      int       `json:"roundIndex"`
	ChoiceID        string    `json:"choiceId"`
	FreeText        string    `json:"freeText"`
	CustomerMessage string    `json:"customerMessage"`
	MarketEvent     string    `json:"marketEvent"`
	ScoreDelta      int       `json:"scoreDelta"`
	Flags           []string  `json:"flags"`
	CreatedAt       time.Time `json:"createdAt"`
}

type Scorecard struct {
	SessionID                   string           `json:"sessionId"`
	ScenarioID                  string           `json:"scenarioId"`
	TotalScore                  int              `json:"totalScore"`
	Grade                       string           `json:"grade"`
	Dimensions                  []DimensionScore `json:"dimensions"`
	AchievedIncreasePct         float64          `json:"achievedIncreasePct"`
	DeltaVsTargetPct            float64          `json:"deltaVsTargetPct"`
	AnnualValuePreservedEUR     float64          `json:"annualValuePreservedEur"`
	EstimatedMarginImpactEUR    float64          `json:"estimatedMarginImpactEur"`
	VolumeRetainedPct           float64          `json:"volumeRetainedPct"`
	ProfitableVolumeRetainedPct float64          `json:"profitableVolumeRetainedPct"`
	StrategicRelationshipRisk   string           `json:"strategicRelationshipRisk"`
	FutureProjectRisk           string           `json:"futureProjectRisk"`
	Summary                     string           `json:"summary"`
	ImprovementBullets          []string         `json:"improvementBullets"`
	BetterAnswer                string           `json:"betterAnswer"`
	NextRecommendedLevel        int              `json:"nextRecommendedLevel"`
	Flags                       []string         `json:"flags"`
}

type DashboardSummary struct {
	CompletedSessions   int              `json:"completedSessions"`
	AverageScore        float64          `json:"averageScore"`
	ScoreByDimension    []DimensionScore `json:"scoreByDimension"`
	CommonWeaknesses    []string         `json:"mostCommonWeaknesses"`
	ImprovementOutcomes []string         `json:"improvementOutcomes"`
	LevelCompletion     map[int]int      `json:"levelCompletion"`
}
