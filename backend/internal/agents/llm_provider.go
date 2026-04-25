package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"price-negotiation-app/backend/internal/models"
)

type OllamaProvider struct {
	BaseURL string
	Model   string
	Client  *http.Client
}

func (p OllamaProvider) Enhance(_ string, source string) (string, error) {
	if p.BaseURL == "" || p.Model == "" {
		return source, errors.New("ollama provider is not configured")
	}
	return source, nil
}

func (p OllamaProvider) ClassifyFreeText(ctx context.Context, scenario models.Scenario, round models.NegotiationRound, answer string) (models.FreeTextAssessment, error) {
	if p.BaseURL == "" || p.Model == "" {
		return models.FreeTextAssessment{}, errors.New("ollama provider is not configured")
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	body, err := json.Marshal(ollamaGenerateRequest{
		Model:  p.Model,
		Prompt: freeTextClassificationPrompt(scenario, round, answer),
		Stream: false,
		Format: "json",
		Options: map[string]any{
			"temperature": 0,
			"top_p":       0.2,
		},
	})
	if err != nil {
		return models.FreeTextAssessment{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(p.BaseURL, "/")+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return models.FreeTextAssessment{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return models.FreeTextAssessment{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return models.FreeTextAssessment{}, fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}
	var generated ollamaGenerateResponse
	if err := json.NewDecoder(resp.Body).Decode(&generated); err != nil {
		return models.FreeTextAssessment{}, err
	}
	raw := generated.Response
	if strings.TrimSpace(raw) == "" {
		raw = generated.Thinking
	}
	var assessment models.FreeTextAssessment
	if err := json.Unmarshal([]byte(extractJSONObject(raw)), &assessment); err != nil {
		return models.FreeTextAssessment{}, fmt.Errorf("ollama classification JSON was invalid: %w", err)
	}
	if assessment.Confidence < 0 || assessment.Confidence > 1 {
		assessment.Confidence = 0
	}
	if strings.TrimSpace(assessment.Rationale) == "" {
		assessment.Rationale = "Local Ollama free-text assessment."
	}
	return assessment, nil
}

type ollamaGenerateRequest struct {
	Model   string         `json:"model"`
	Prompt  string         `json:"prompt"`
	Stream  bool           `json:"stream"`
	Format  string         `json:"format"`
	Options map[string]any `json:"options,omitempty"`
}

type ollamaGenerateResponse struct {
	Response string `json:"response"`
	Thinking string `json:"thinking"`
}

func freeTextClassificationPrompt(scenario models.Scenario, round models.NegotiationRound, answer string) string {
	contextBytes, _ := json.Marshal(struct {
		ScenarioID       string   `json:"scenarioId"`
		Level            int      `json:"level"`
		TargetIncrease   float64  `json:"targetIncreasePct"`
		MinimumIncrease  float64  `json:"minimumIncreasePct"`
		WalkAway         string   `json:"walkAwayCondition"`
		CustomerMessage  string   `json:"customerMessage"`
		MarketEvent      string   `json:"marketEvent"`
		TrapType         string   `json:"trapType"`
		CustomerTraps    []string `json:"customerTraps"`
		CompetitorTraps  []string `json:"competitorTraps"`
		RecommendedLogic string   `json:"recommendedStrategy"`
	}{
		ScenarioID:       scenario.ID,
		Level:            scenario.Level,
		TargetIncrease:   scenario.TargetIncreasePct,
		MinimumIncrease:  scenario.MinimumIncreasePct,
		WalkAway:         scenario.WalkAwayCondition,
		CustomerMessage:  round.CustomerMessage,
		MarketEvent:      round.MarketEvent,
		TrapType:         round.TrapType,
		CustomerTraps:    scenario.Details.CustomerTraps,
		CompetitorTraps:  scenario.Details.CompetitorTraps,
		RecommendedLogic: scenario.Details.RecommendedStrategy,
	})
	return fmt.Sprintf(`You classify a salesperson's free-text answer in a price-increase negotiation simulator.
Return only valid JSON. Do not include markdown or prose outside JSON.

Set each boolean according to the meaning of the answer, not only keywords.
Use this schema exactly:
{
  "value_framed": boolean,
  "competitor_claim_validated": boolean,
  "counter_value_required": boolean,
  "escalation_trap_failed": boolean,
  "unilateral_concession": boolean,
  "price_increase_protected": boolean,
  "customer_prioritized": boolean,
  "project_separated": boolean,
  "close_documented": boolean,
  "confidence": number,
  "rationale": string
}

Definitions:
- value_framed: answer links price to application value, risk reduction, validation history, switching cost, or technical benefit.
- competitor_claim_validated: answer checks or challenges competitor claims, execution level, approval status, reliability, or technical weakness before reacting.
- counter_value_required: any concession is explicitly conditional on measurable counter-value such as volume commitment, contract term, payment terms, forecast, or complexity reduction.
- escalation_trap_failed: answer tells the customer a manager/executive escalation may decide or improve conditions.
- unilateral_concession: answer freezes, discounts, delays, or reduces price without measurable counter-value.
- price_increase_protected: answer defends target/announced increase, minimum, price correction, or price integrity.
- customer_prioritized: answer segments volume/application value or accepts losing low-value volume to protect high-value business.
- project_separated: answer separates running-business price correction from future project/resources/milestones.
- close_documented: answer defines next step, owner, date, written condition, documented deviation, or final proposal.

Scenario context:
%s

Salesperson answer:
%q`, string(contextBytes), answer)
}

func extractJSONObject(value string) string {
	trimmed := strings.TrimSpace(value)
	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start >= 0 && end >= start {
		return trimmed[start : end+1]
	}
	return trimmed
}
