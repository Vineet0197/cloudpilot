package outbound

import (
	"context"
	"testing"

	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
)

type policyEvaluatorStub struct{}

func (policyEvaluatorStub) Evaluate(context.Context, PolicyEvaluationRequest) (policydomain.Evaluation, error) {
	return policydomain.Evaluation{}, nil
}

func TestPolicyEvaluatorContract(t *testing.T) {
	var _ PolicyEvaluator = policyEvaluatorStub{}
}
