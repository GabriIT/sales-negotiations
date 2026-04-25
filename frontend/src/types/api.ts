export type MaterialFamily = {
  code: string;
  name: string;
  typicalValueStory: string;
  announcedIncreasePct: number;
  targetIncreasePct: number;
};

export type Customer = {
  id: string;
  name: string;
  segment: string;
  annualVolumeTons: number;
  currentPriceEurKg: number;
  grossMarginPct: number;
  strategicTier: string;
  priceSensitivity: number;
  approvedAlternative: boolean;
  alternativeReadiness: number;
  switchingCost: string;
  emsDesignContribution: string;
  activeProjectRisk: boolean;
  activeProjectDescription: string;
  purchaserStyle: string;
  relationshipStrength: number;
  technicalDependency: number;
  decisionDeadlineDays: number;
};

export type Competitor = {
  id: string;
  name: string;
  pfamCode: string;
  announcedIncreasePct: number;
  actualExecutionPct: number;
  compromiseProbability: number;
  technicalApprovalStatusAtCustomer: string;
  knownWeakness: string;
  intelReliability: number;
};

export type DecisionChoice = {
  id: string;
  label: string;
  outcome: string;
  scoreImpact: Record<string, number>;
  flags: string[];
  achievedIncreasePct?: number;
  volumeRetainedPct?: number;
  endsSession: boolean;
};

export type NegotiationRound = {
  id: string;
  customerMessage: string;
  marketEvent: string;
  intent: string;
  pressureLevel: number;
  trapType: string;
  choices: DecisionChoice[];
};

export type Scenario = {
  id: string;
  level: number;
  title: string;
  focus: string;
  difficulty: string;
  material: MaterialFamily;
  customer: Customer;
  competitor: Competitor;
  announcedIncreasePct: number;
  targetIncreasePct: number;
  minimumIncreasePct: number;
  walkAwayCondition: string;
  details: {
    valueProofPoints: string[];
    customerTraps: string[];
    competitorTraps: string[];
    internalPressure: string;
    activeProjectImplications: string;
    recommendedStrategy: string;
    volumeAtRiskPct: number;
    relationshipRisk: string;
  };
  rounds: NegotiationRound[];
};

export type PreparationSubmission = {
  targetIncreasePct: number;
  minimumIncreasePct: number;
  walkAwayCondition: string;
  selectedValueDrivers: string[];
  competitorIntelChecked: boolean;
  plannedConcession: string;
  meetingObjective: string;
};

export type Session = {
  id: string;
  userName: string;
  scenarioId: string;
  state: string;
  currentRound: number;
  preparation?: PreparationSubmission;
  dimensionScores: Record<string, number>;
  flags: string[];
  achievedIncreasePct: number;
  volumeRetainedPct: number;
};

export type TurnHistoryRecord = {
  id: string;
  roundIndex: number;
  choiceId: string;
  freeText: string;
  customerMessage: string;
  marketEvent: string;
  scoreDelta: number;
  flags: string[];
  createdAt: string;
};

export type SessionStateResponse = {
  session: Session;
  scenario: Scenario;
  currentMessage: string;
  marketEvent: string;
  choices: DecisionChoice[];
  turns: TurnHistoryRecord[];
};

export type TurnResponse = {
  turnId: string;
  customerMessage: string;
  marketEvent: string;
  scoreDelta: number;
  flags: string[];
  sessionState: string;
  nextChoices: DecisionChoice[];
  currentRound: number;
};

export type DimensionScore = {
  key: string;
  label: string;
  maxScore: number;
  score: number;
};

export type Scorecard = {
  sessionId: string;
  scenarioId: string;
  totalScore: number;
  grade: string;
  dimensions: DimensionScore[];
  achievedIncreasePct: number;
  deltaVsTargetPct: number;
  annualValuePreservedEur: number;
  estimatedMarginImpactEur: number;
  volumeRetainedPct: number;
  profitableVolumeRetainedPct: number;
  strategicRelationshipRisk: string;
  futureProjectRisk: string;
  summary: string;
  improvementBullets: string[];
  betterAnswer: string;
  nextRecommendedLevel: number;
  flags: string[];
};

export type DashboardSummary = {
  completedSessions: number;
  averageScore: number;
  scoreByDimension: DimensionScore[];
  mostCommonWeaknesses: string[];
  improvementOutcomes: string[];
  levelCompletion: Record<number, number>;
};
