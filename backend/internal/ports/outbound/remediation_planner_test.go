package outbound

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
)

type remediationPlannerStub struct{}

func (remediationPlannerStub) Plan(context.Context, RemediationPlanningRequest) ([]*remediation.Plan, error) {
	return nil, nil
}

func TestRemediationPlannerContract(t *testing.T) {
	var _ RemediationPlanner = remediationPlannerStub{}
}
