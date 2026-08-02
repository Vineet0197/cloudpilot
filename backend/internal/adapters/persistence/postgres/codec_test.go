package postgres

import (
	"testing"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
)

func TestInvestigationCodecPreservesEvidenceAndHypotheses(t *testing.T) {
	startedAt := time.Now().UTC()
	item, err := investigationdomain.New(investigationdomain.NewInvestigationParams{
		ID:          "inv-1",
		IncidentID:  "inc-1",
		ServiceID:   "checkout",
		Environment: "prod",
		PackIDs:     []investigationdomain.PackID{"kubernetes"},
		StartedBy:   "tester",
		StartedAt:   startedAt,
	})
	if err != nil {
		t.Fatalf("new investigation: %v", err)
	}
	evidence, err := investigationdomain.NewEvidence(investigationdomain.NewEvidenceParams{
		ID:          "ev-1",
		Source:      "kubernetes",
		Query:       "kubectl get pods",
		RawRef:      "raw-ref",
		Summary:     "Pods restarted repeatedly.",
		Severity:    investigationdomain.SeverityWarning,
		Confidence:  0.8,
		CollectedAt: startedAt,
	})
	if err != nil {
		t.Fatalf("new evidence: %v", err)
	}
	if err := item.AddEvidence(evidence); err != nil {
		t.Fatalf("add evidence: %v", err)
	}
	hypothesis, err := investigationdomain.NewHypothesis(investigationdomain.NewHypothesisParams{
		ID:                    "hyp-1",
		Statement:             "Recent rollout caused restarts.",
		Confidence:            0.7,
		SupportingEvidenceIDs: []investigationdomain.EvidenceID{"ev-1"},
	})
	if err != nil {
		t.Fatalf("new hypothesis: %v", err)
	}
	if err := item.AddHypothesis(hypothesis); err != nil {
		t.Fatalf("add hypothesis: %v", err)
	}

	data, err := marshalJSON(investigationRecordFromSnapshot(item.Snapshot()))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	roundTripped, err := investigationFromJSON(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got := roundTripped.Evidence(); len(got) != 1 || got[0].Summary() != "Pods restarted repeatedly." {
		t.Fatalf("evidence = %+v, want preserved summary", got)
	}
	if got := roundTripped.Hypotheses(); len(got) != 1 || got[0].Statement() != "Recent rollout caused restarts." {
		t.Fatalf("hypotheses = %+v, want preserved statement", got)
	}
}

func TestRemediationCodecPreservesActionState(t *testing.T) {
	action, err := remediationdomain.NewAction(remediationdomain.NewActionParams{
		ID:            "act-1",
		RemediationID: "rem-1",
		Type:          remediationdomain.ActionTypeRunbook,
		Target:        "checkout runbook",
		Payload:       map[string]any{"step": "verify"},
		DryRunResult:  "No mutation.",
	})
	if err != nil {
		t.Fatalf("new action: %v", err)
	}
	if err := action.Approve("tester", time.Now().UTC()); err != nil {
		t.Fatalf("approve action: %v", err)
	}
	plan, err := remediationdomain.NewPlan(remediationdomain.NewPlanParams{
		ID:               "rem-1",
		Title:            "Verify service health",
		Risk:             remediationdomain.RiskLow,
		BlastRadius:      "checkout only",
		Steps:            []string{"Open runbook", "Verify alerts"},
		Rollback:         "No rollback required.",
		RequiresApproval: true,
		Actions:          []remediationdomain.Action{action},
	})
	if err != nil {
		t.Fatalf("new plan: %v", err)
	}

	data, err := marshalJSON(remediationRecordFromPlans([]*remediationdomain.Plan{plan}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	plans, err := plansFromJSON(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	actions := plans[0].Actions()
	if len(actions) != 1 || actions[0].ApprovalStatus() != remediationdomain.ApprovalApproved {
		t.Fatalf("actions = %+v, want approved state", actions)
	}
}

func TestIncidentSnapshotStillUsesStandardJSON(t *testing.T) {
	item, err := incidentdomain.New(incidentdomain.NewIncidentParams{
		ID:          "inc-1",
		Title:       "Checkout restarts",
		Summary:     "Pods restarted.",
		Source:      "alert",
		Severity:    incidentdomain.SeveritySEV2,
		ServiceID:   "checkout",
		Environment: "prod",
		TimeWindow:  "last_30m",
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("new incident: %v", err)
	}
	data, err := marshalJSON(item.Snapshot())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var snapshot incidentdomain.Snapshot
	if err := unmarshalJSON(data, &snapshot); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	roundTripped, err := incidentdomain.Rehydrate(snapshot)
	if err != nil {
		t.Fatalf("rehydrate: %v", err)
	}
	if roundTripped.Title() != item.Title() {
		t.Fatalf("title = %s, want %s", roundTripped.Title(), item.Title())
	}
}
