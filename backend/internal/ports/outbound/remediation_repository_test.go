package outbound

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
)

type remediationRepositoryStub struct{}

func (remediationRepositoryStub) Save(context.Context, investigation.ID, []*remediation.Plan) error {
	return nil
}

func (remediationRepositoryStub) FindByInvestigationID(context.Context, investigation.ID) ([]*remediation.Plan, error) {
	return nil, nil
}

func (remediationRepositoryStub) FindAction(context.Context, remediation.ActionID) (RemediationActionRef, error) {
	return RemediationActionRef{}, nil
}

func (remediationRepositoryStub) UpdatePlan(context.Context, investigation.ID, *remediation.Plan) error {
	return nil
}

func TestRemediationRepositoryContract(t *testing.T) {
	var _ RemediationRepository = remediationRepositoryStub{}
}
