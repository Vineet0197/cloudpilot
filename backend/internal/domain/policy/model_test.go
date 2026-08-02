package policy

import (
	"errors"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

func TestRuleRequiresApprovalForProductionGitOpsAction(t *testing.T) {
	rule, err := NewRule(NewRuleParams{
		ID:              "prod-gitops-approval",
		Name:            "Production GitOps approval",
		Environments:    []Environment{"prod-us"},
		ActionTypes:     []remediation.ActionType{remediation.ActionTypeGitOpsPatch},
		MaxAutoRisk:     remediation.RiskLow,
		RequireApproval: true,
		Reason:          "production GitOps actions require operator approval",
	})
	if err != nil {
		t.Fatalf("NewRule returned error: %v", err)
	}

	evaluation := rule.Evaluate(validProfile(t), validAction(t), validPlan(t, remediation.RiskLow, false))
	if evaluation.Decision != DecisionRequireApproval {
		t.Fatalf("decision = %s, want %s", evaluation.Decision, DecisionRequireApproval)
	}
}

func TestRuleDeniesBlockedRisk(t *testing.T) {
	rule, err := NewRule(NewRuleParams{
		ID:           "deny-high-risk",
		Name:         "Deny high risk",
		BlockedRisks: []remediation.Risk{remediation.RiskHigh},
		Reason:       "high-risk changes are blocked by policy",
	})
	if err != nil {
		t.Fatalf("NewRule returned error: %v", err)
	}

	evaluation := rule.Evaluate(validProfile(t), validAction(t), validPlan(t, remediation.RiskHigh, false))
	if evaluation.Decision != DecisionDeny {
		t.Fatalf("decision = %s, want %s", evaluation.Decision, DecisionDeny)
	}
}

func TestSetDenyOverridesApproval(t *testing.T) {
	approval, err := NewRule(NewRuleParams{
		ID:              "approval",
		Name:            "Require approval",
		RequireApproval: true,
		Reason:          "approval required",
	})
	if err != nil {
		t.Fatalf("NewRule approval returned error: %v", err)
	}
	deny, err := NewRule(NewRuleParams{
		ID:           "deny",
		Name:         "Deny high risk",
		BlockedRisks: []remediation.Risk{remediation.RiskHigh},
		Reason:       "high-risk changes are blocked",
	})
	if err != nil {
		t.Fatalf("NewRule deny returned error: %v", err)
	}
	set, err := NewSet(NewSetParams{ID: "default", Name: "Default policy", Rules: []Rule{approval, deny}})
	if err != nil {
		t.Fatalf("NewSet returned error: %v", err)
	}

	evaluation := set.Evaluate(validProfile(t), validAction(t), validPlan(t, remediation.RiskHigh, false))
	if evaluation.Decision != DecisionDeny {
		t.Fatalf("decision = %s, want %s", evaluation.Decision, DecisionDeny)
	}
}

func TestRuleDoesNotApplyToDifferentEnvironment(t *testing.T) {
	rule, err := NewRule(NewRuleParams{
		ID:              "prod-approval",
		Name:            "Production approval",
		Environments:    []Environment{"stage"},
		RequireApproval: true,
		Reason:          "stage approval required",
	})
	if err != nil {
		t.Fatalf("NewRule returned error: %v", err)
	}

	evaluation := rule.Evaluate(validProfile(t), validAction(t), validPlan(t, remediation.RiskLow, false))
	if evaluation.Decision != DecisionAllow {
		t.Fatalf("decision = %s, want %s", evaluation.Decision, DecisionAllow)
	}
}

func TestNewRuleRejectsInvalidRisk(t *testing.T) {
	_, err := NewRule(NewRuleParams{
		ID:          "bad",
		Name:        "Bad rule",
		MaxAutoRisk: "extreme",
		Reason:      "bad risk",
	})
	if !errors.Is(err, ErrInvalidPolicy) {
		t.Fatalf("err = %v, want ErrInvalidPolicy", err)
	}
}

func validProfile(t *testing.T) *servicedomain.Profile {
	t.Helper()
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "prod-us",
		Namespace:   "shopstack",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"kubernetes", "gitops"},
	})
	if err != nil {
		t.Fatalf("NewProfile returned error: %v", err)
	}
	return profile
}

func validAction(t *testing.T) remediation.Action {
	t.Helper()
	action, err := remediation.NewAction(remediation.NewActionParams{
		ID:            "act-1",
		RemediationID: "rem-1",
		Type:          remediation.ActionTypeGitOpsPatch,
		Target:        "apps/checkout-api/deployment.yaml",
		Payload:       map[string]any{"op": "replace"},
	})
	if err != nil {
		t.Fatalf("NewAction returned error: %v", err)
	}
	return action
}

func validPlan(t *testing.T, risk remediation.Risk, requiresApproval bool) *remediation.Plan {
	t.Helper()
	plan, err := remediation.NewPlan(remediation.NewPlanParams{
		ID:               "rem-1",
		Title:            "Revert bad config",
		Risk:             risk,
		BlastRadius:      "checkout-api only",
		Steps:            []string{"Patch manifest"},
		Rollback:         "Revert patch",
		RequiresApproval: requiresApproval,
	})
	if err != nil {
		t.Fatalf("NewPlan returned error: %v", err)
	}
	return plan
}
