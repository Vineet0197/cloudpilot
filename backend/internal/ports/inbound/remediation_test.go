package inbound

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
)

type remediationUseCaseStub struct{}

func (remediationUseCaseStub) ListRemediations(context.Context, ListRemediationsQuery) ([]*remediation.Plan, error) {
	return nil, nil
}

func (remediationUseCaseStub) ProposeRemediation(context.Context, ProposeRemediationCommand) ([]*remediation.Plan, error) {
	return nil, nil
}

func (remediationUseCaseStub) ApproveAction(context.Context, ApproveActionCommand) (remediation.Action, error) {
	return remediation.Action{}, nil
}

func (remediationUseCaseStub) RejectAction(context.Context, RejectActionCommand) (remediation.Action, error) {
	return remediation.Action{}, nil
}

func (remediationUseCaseStub) DryRunAction(context.Context, DryRunActionCommand) (ActionResult, error) {
	return ActionResult{}, nil
}

func (remediationUseCaseStub) ExecuteAction(context.Context, ExecuteActionCommand) (ActionResult, error) {
	return ActionResult{}, nil
}

func TestRemediationUseCaseContract(t *testing.T) {
	var _ RemediationUseCase = remediationUseCaseStub{}
}
