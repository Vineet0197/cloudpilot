package remediation

import (
	"errors"
	"testing"
	"time"
)

func TestNewPlanCreatesValidRemediation(t *testing.T) {
	action := validAction(t, "act-1")
	plan, err := NewPlan(NewPlanParams{
		ID:               "rem-1",
		Title:            "Revert bad configuration",
		Risk:             RiskLow,
		BlastRadius:      "checkout-api only",
		Steps:            []string{"Patch manifest", "Run dry run", "Sync GitOps"},
		Rollback:         "Revert the manifest commit.",
		RequiresApproval: true,
		Actions:          []Action{action},
	})
	if err != nil {
		t.Fatalf("NewPlan returned error: %v", err)
	}

	if !plan.RequiresApproval() {
		t.Fatalf("RequiresApproval = false, want true")
	}
	if len(plan.Actions()) != 1 {
		t.Fatalf("actions = %d, want 1", len(plan.Actions()))
	}
}

func TestNewPlanRejectsInvalidRisk(t *testing.T) {
	_, err := NewPlan(NewPlanParams{
		ID:          "rem-1",
		Title:       "Revert bad configuration",
		Risk:        "unsafe",
		BlastRadius: "checkout-api only",
		Steps:       []string{"Patch manifest"},
		Rollback:    "Revert the manifest commit.",
	})
	if !errors.Is(err, ErrInvalidRemediation) {
		t.Fatalf("err = %v, want ErrInvalidRemediation", err)
	}
}

func TestAddActionRejectsDuplicate(t *testing.T) {
	plan := validPlan(t)
	action := validAction(t, "act-1")

	if err := plan.AddAction(action); err != nil {
		t.Fatalf("AddAction returned error: %v", err)
	}
	err := plan.AddAction(action)
	if !errors.Is(err, ErrDuplicateAction) {
		t.Fatalf("err = %v, want ErrDuplicateAction", err)
	}
}

func TestActionApprovalLifecycle(t *testing.T) {
	action := validAction(t, "act-1")

	if err := action.Approve("operator", time.Time{}); err != nil {
		t.Fatalf("Approve returned error: %v", err)
	}
	if err := action.MarkExecuted("patched successfully", time.Time{}); err != nil {
		t.Fatalf("MarkExecuted returned error: %v", err)
	}
	if action.ApprovalStatus() != ApprovalExecuted {
		t.Fatalf("status = %s, want %s", action.ApprovalStatus(), ApprovalExecuted)
	}
}

func TestActionCannotExecuteBeforeApproval(t *testing.T) {
	action := validAction(t, "act-1")

	err := action.MarkExecuted("patched successfully", time.Time{})
	if !errors.Is(err, ErrInvalidActionTransition) {
		t.Fatalf("err = %v, want ErrInvalidActionTransition", err)
	}
}

func validPlan(t *testing.T) *Plan {
	t.Helper()
	plan, err := NewPlan(NewPlanParams{
		ID:          "rem-1",
		Title:       "Revert bad configuration",
		Risk:        RiskLow,
		BlastRadius: "checkout-api only",
		Steps:       []string{"Patch manifest"},
		Rollback:    "Revert the manifest commit.",
	})
	if err != nil {
		t.Fatalf("NewPlan returned error: %v", err)
	}
	return plan
}

func validAction(t *testing.T, id ActionID) Action {
	t.Helper()
	action, err := NewAction(NewActionParams{
		ID:            id,
		RemediationID: "rem-1",
		Type:          ActionTypeGitOpsPatch,
		Target:        "apps/checkout-api/deployment.yaml",
		Payload:       map[string]any{"op": "replace"},
		DryRunResult:  "PASS",
	})
	if err != nil {
		t.Fatalf("NewAction returned error: %v", err)
	}
	return action
}
