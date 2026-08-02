package demo

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type RemediationPlanner struct{}

var _ outbound.RemediationPlanner = (*RemediationPlanner)(nil)

func NewRemediationPlanner() *RemediationPlanner {
	return &RemediationPlanner{}
}

func (p *RemediationPlanner) Plan(context.Context, outbound.RemediationPlanningRequest) ([]*remediation.Plan, error) {
	action, err := remediation.NewAction(remediation.NewActionParams{
		ID:            "act-demo-gitops-patch",
		RemediationID: "rem-demo-safe-rollback",
		Type:          remediation.ActionTypeGitOpsPatch,
		Target:        "configured service manifest",
		Payload:       map[string]any{"mode": "demo", "operation": "rollback_candidate"},
		DryRunResult:  "PASS: demo patch is syntactically valid and limited to the configured service profile.",
	})
	if err != nil {
		return nil, err
	}
	plan, err := remediation.NewPlan(remediation.NewPlanParams{
		ID:          "rem-demo-safe-rollback",
		Title:       "Prepare a scoped GitOps rollback candidate",
		Risk:        remediation.RiskLow,
		BlastRadius: "configured service only",
		Steps: []string{
			"Review recent desired-state change for the configured service.",
			"Prepare a rollback candidate for the suspected configuration regression.",
			"Run dry-run validation before execution.",
			"Execute only after policy and approval gates pass.",
		},
		Rollback:         "Revert the generated GitOps patch and re-run verification.",
		RequiresApproval: true,
		Actions:          []remediation.Action{action},
	})
	if err != nil {
		return nil, err
	}
	return []*remediation.Plan{plan}, nil
}
