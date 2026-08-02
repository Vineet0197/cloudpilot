package outbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
)

type RemediationRepository interface {
	Save(ctx context.Context, investigationID investigation.ID, plans []*remediation.Plan) error
	FindByInvestigationID(ctx context.Context, investigationID investigation.ID) ([]*remediation.Plan, error)
	FindAction(ctx context.Context, actionID remediation.ActionID) (RemediationActionRef, error)
	UpdatePlan(ctx context.Context, investigationID investigation.ID, plan *remediation.Plan) error
}

type RemediationActionRef struct {
	InvestigationID investigation.ID
	Plan            *remediation.Plan
	Action          remediation.Action
}
