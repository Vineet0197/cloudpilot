package planning

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/adapters/ai/common"
	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

func TestHypothesisRankerMapsProviderJSONToDomain(t *testing.T) {
	ranker := NewHypothesisRanker(fakeGenerator{output: map[string]any{
		"hypotheses": []map[string]any{
			{
				"id":                         "hyp-ai-primary",
				"statement":                  "Pod restarts are most likely related to the recent rollout.",
				"confidence":                 0.82,
				"supporting_evidence_ids":    []string{"ev-1"},
				"contradicting_evidence_ids": []string{"ev-unknown"},
			},
		},
	}})

	hypotheses, err := ranker.Rank(context.Background(), outbound.HypothesisRankingRequest{
		Incident: testIncident(t),
		Service:  testService(t),
		Evidence: []investigationdomain.Evidence{testEvidence(t)},
	})
	if err != nil {
		t.Fatalf("Rank returned error: %v", err)
	}
	if len(hypotheses) != 1 {
		t.Fatalf("hypotheses count = %d, want 1", len(hypotheses))
	}
	if got := hypotheses[0].SupportingEvidenceIDs(); len(got) != 1 || got[0] != "ev-1" {
		t.Fatalf("supporting evidence = %+v, want ev-1 only", got)
	}
	if got := hypotheses[0].ContradictingEvidenceIDs(); len(got) != 0 {
		t.Fatalf("contradicting evidence = %+v, want unknown IDs filtered", got)
	}
}

func TestRemediationPlannerMapsProviderJSONToDomain(t *testing.T) {
	planner := NewRemediationPlanner(fakeGenerator{output: map[string]any{
		"plans": []map[string]any{
			{
				"id":           "rem-ai-rollback",
				"title":        "Prepare scoped rollout rollback",
				"risk":         "low",
				"blast_radius": "checkout-api only",
				"steps":        []string{"Verify rollout evidence", "Prepare rollback patch", "Run dry-run"},
				"rollback":     "Revert the generated patch and re-run verification.",
				"actions": []map[string]any{
					{
						"id":             "act-ai-rollback",
						"type":           "gitops_patch",
						"target":         "checkout-api manifest",
						"payload":        map[string]any{"operation": "prepare_rollback"},
						"dry_run_result": "Dry-run must pass before approval.",
					},
				},
			},
		},
	}})

	plans, err := planner.Plan(context.Background(), outbound.RemediationPlanningRequest{
		Incident:   testIncident(t),
		Service:    testService(t),
		Evidence:   []investigationdomain.Evidence{testEvidence(t)},
		Hypotheses: []investigationdomain.Hypothesis{testHypothesis(t)},
	})
	if err != nil {
		t.Fatalf("Plan returned error: %v", err)
	}
	if len(plans) != 1 {
		t.Fatalf("plans count = %d, want 1", len(plans))
	}
	if !plans[0].RequiresApproval() {
		t.Fatalf("plan should require approval")
	}
	actions := plans[0].Actions()
	if len(actions) != 1 {
		t.Fatalf("actions count = %d, want 1", len(actions))
	}
	if actions[0].Type() != remediationdomain.ActionTypeGitOpsPatch {
		t.Fatalf("action type = %s, want gitops_patch", actions[0].Type())
	}
}

type fakeGenerator struct {
	output map[string]any
}

func (g fakeGenerator) GenerateJSON(_ context.Context, request common.JSONRequest, target any) error {
	if request.Instructions == "" || request.Input == "" || request.Name == "" || request.Schema == nil {
		return common.ErrModelResponse
	}
	data, err := json.Marshal(g.output)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func testIncident(t *testing.T) *incidentdomain.Incident {
	t.Helper()
	incident, err := incidentdomain.New(incidentdomain.NewIncidentParams{
		ID:          "inc-1",
		Title:       "Checkout restarts",
		Summary:     "Pods restarted repeatedly after rollout.",
		Source:      "alert",
		Severity:    incidentdomain.SeveritySEV2,
		ServiceID:   "checkout-api",
		Environment: "prod",
		TimeWindow:  "last_30m",
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("incident New returned error: %v", err)
	}
	return incident
}

func testService(t *testing.T) *servicedomain.Profile {
	t.Helper()
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "prod",
		Namespace:   "checkout",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"kubernetes"},
	})
	if err != nil {
		t.Fatalf("profile New returned error: %v", err)
	}
	return profile
}

func testEvidence(t *testing.T) investigationdomain.Evidence {
	t.Helper()
	evidence, err := investigationdomain.NewEvidence(investigationdomain.NewEvidenceParams{
		ID:         "ev-1",
		Source:     "kubernetes",
		Query:      "kubectl get pods",
		Summary:    "Pods have high restart counts.",
		Severity:   investigationdomain.SeverityWarning,
		Confidence: 0.8,
	})
	if err != nil {
		t.Fatalf("evidence New returned error: %v", err)
	}
	return evidence
}

func testHypothesis(t *testing.T) investigationdomain.Hypothesis {
	t.Helper()
	hypothesis, err := investigationdomain.NewHypothesis(investigationdomain.NewHypothesisParams{
		ID:                    "hyp-1",
		Statement:             "Recent rollout caused restarts.",
		Confidence:            0.82,
		SupportingEvidenceIDs: []investigationdomain.EvidenceID{"ev-1"},
	})
	if err != nil {
		t.Fatalf("hypothesis New returned error: %v", err)
	}
	return hypothesis
}
