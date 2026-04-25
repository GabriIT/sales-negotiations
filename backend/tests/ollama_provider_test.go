package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"price-negotiation-app/backend/internal/agents"
	"price-negotiation-app/backend/internal/models"
)

func TestOllamaProviderClassifiesFreeTextJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if req["model"] != "qwen3.5:9b" {
			t.Fatalf("unexpected model: %v", req["model"])
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"response": `{
				"value_framed": true,
				"competitor_claim_validated": true,
				"counter_value_required": true,
				"escalation_trap_failed": false,
				"unilateral_concession": false,
				"price_increase_protected": true,
				"customer_prioritized": false,
				"project_separated": false,
				"close_documented": true,
				"confidence": 0.91,
				"rationale": "The answer validates the competitor claim and protects the increase."
			}`,
		})
	}))
	defer server.Close()

	provider := agents.OllamaProvider{BaseURL: server.URL, Model: "qwen3.5:9b", Client: server.Client()}
	assessment, err := provider.ClassifyFreeText(context.Background(), models.Scenario{
		ID:                 "scenario",
		TargetIncreasePct:  7.5,
		MinimumIncreasePct: 6,
	}, models.NegotiationRound{CustomerMessage: "Competitor did not increase."}, "I will verify the claim and defend the value behind the increase.")
	if err != nil {
		t.Fatalf("classify free text: %v", err)
	}
	if !assessment.ValueFramed || !assessment.CompetitorClaimValidated || !assessment.PriceIncreaseProtected {
		t.Fatalf("unexpected assessment: %#v", assessment)
	}
}

func TestOllamaProviderAcceptsThinkingJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"response": "",
			"thinking": `{
				"value_framed": true,
				"competitor_claim_validated": false,
				"counter_value_required": false,
				"escalation_trap_failed": false,
				"unilateral_concession": false,
				"price_increase_protected": true,
				"customer_prioritized": false,
				"project_separated": false,
				"close_documented": false,
				"confidence": 0.8,
				"rationale": "JSON was returned in thinking."
			}`,
		})
	}))
	defer server.Close()

	provider := agents.OllamaProvider{BaseURL: server.URL, Model: "qwen3.5:9b", Client: server.Client()}
	assessment, err := provider.ClassifyFreeText(context.Background(), models.Scenario{}, models.NegotiationRound{}, "Protect the price increase.")
	if err != nil {
		t.Fatalf("classify free text: %v", err)
	}
	if !assessment.ValueFramed || !assessment.PriceIncreaseProtected {
		t.Fatalf("unexpected assessment: %#v", assessment)
	}
}
