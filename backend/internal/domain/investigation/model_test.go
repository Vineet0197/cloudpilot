package investigation

import (
	"errors"
	"testing"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
)

func TestNewInvestigationCreatesPendingAggregate(t *testing.T) {
	startedAt := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)

	created, err := New(NewInvestigationParams{
		ID:          "inv-1",
		IncidentID:  "inc-1",
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		PackIDs:     []PackID{"kubernetes", "observability", "kubernetes"},
		StartedBy:   "operator",
		StartedAt:   startedAt,
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if created.Status() != StatusPending {
		t.Fatalf("status = %s, want %s", created.Status(), StatusPending)
	}
	if len(created.PackIDs()) != 2 {
		t.Fatalf("pack count = %d, want 2", len(created.PackIDs()))
	}
}

func TestInvestigationLifecycle(t *testing.T) {
	created := validInvestigation(t)

	if err := created.Start("collect_evidence", time.Time{}); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if err := created.AwaitApproval(time.Time{}); err != nil {
		t.Fatalf("AwaitApproval returned error: %v", err)
	}
	if err := created.Complete(time.Time{}); err != nil {
		t.Fatalf("Complete returned error: %v", err)
	}
	if created.CompletedAt() == nil {
		t.Fatalf("CompletedAt is nil")
	}
}

func TestCompletedInvestigationCannotStartAgain(t *testing.T) {
	created := validInvestigation(t)
	_ = created.Start("collect_evidence", time.Time{})
	_ = created.Complete(time.Time{})

	err := created.Start("collect_evidence", time.Time{})
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("err = %v, want ErrInvalidTransition", err)
	}
}

func TestAddEvidenceRejectsDuplicates(t *testing.T) {
	created := validInvestigation(t)
	evidence := validEvidence(t, "ev-1")

	if err := created.AddEvidence(evidence); err != nil {
		t.Fatalf("AddEvidence returned error: %v", err)
	}
	err := created.AddEvidence(evidence)
	if !errors.Is(err, ErrDuplicateEvidence) {
		t.Fatalf("err = %v, want ErrDuplicateEvidence", err)
	}
}

func TestHypothesesAreRankedByConfidence(t *testing.T) {
	created := validInvestigation(t)
	low := validHypothesis(t, "hyp-low", 0.25)
	high := validHypothesis(t, "hyp-high", 0.92)

	if err := created.AddHypothesis(low); err != nil {
		t.Fatalf("AddHypothesis low returned error: %v", err)
	}
	if err := created.AddHypothesis(high); err != nil {
		t.Fatalf("AddHypothesis high returned error: %v", err)
	}

	ranked := created.Hypotheses()
	if ranked[0].ID() != "hyp-high" {
		t.Fatalf("top hypothesis = %s, want hyp-high", ranked[0].ID())
	}
}

func TestRehydrateValidatesSnapshot(t *testing.T) {
	now := time.Now().UTC()
	_, err := Rehydrate(Snapshot{
		ID:          "inv-1",
		IncidentID:  "inc-1",
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		PackIDs:     []PackID{"kubernetes"},
		Status:      StatusRunning,
		CurrentStep: "collect_evidence",
		StartedBy:   "operator",
		StartedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatalf("Rehydrate returned error: %v", err)
	}
}

func validInvestigation(t *testing.T) *Investigation {
	t.Helper()
	created, err := New(NewInvestigationParams{
		ID:          "inv-1",
		IncidentID:  incidentdomain.ID("inc-1"),
		ServiceID:   incidentdomain.ServiceID("checkout-api"),
		Environment: incidentdomain.Environment("prod-us"),
		PackIDs:     []PackID{"kubernetes", "observability"},
		StartedBy:   "operator",
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	return created
}

func validEvidence(t *testing.T, id EvidenceID) Evidence {
	t.Helper()
	evidence, err := NewEvidence(NewEvidenceParams{
		ID:         id,
		Source:     "Kubernetes",
		Query:      "list pods",
		RawRef:     "fixture://pods",
		Summary:    "Pods are restarting after rollout.",
		Severity:   SeverityWarning,
		Confidence: 0.85,
	})
	if err != nil {
		t.Fatalf("NewEvidence returned error: %v", err)
	}
	return evidence
}

func validHypothesis(t *testing.T, id HypothesisID, confidence Confidence) Hypothesis {
	t.Helper()
	hypothesis, err := NewHypothesis(NewHypothesisParams{
		ID:                    id,
		Statement:             "Recent rollout likely introduced a dependency configuration regression.",
		Confidence:            confidence,
		SupportingEvidenceIDs: []EvidenceID{"ev-1"},
	})
	if err != nil {
		t.Fatalf("NewHypothesis returned error: %v", err)
	}
	return hypothesis
}
