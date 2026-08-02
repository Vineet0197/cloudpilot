package demo

import (
	"context"

	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type PolicyEvaluator struct{}

var _ outbound.PolicyEvaluator = (*PolicyEvaluator)(nil)

func NewPolicyEvaluator() *PolicyEvaluator {
	return &PolicyEvaluator{}
}

func (e *PolicyEvaluator) Evaluate(_ context.Context, request outbound.PolicyEvaluationRequest) (policydomain.Evaluation, error) {
	return request.PolicySet.Evaluate(request.Service, request.Action, request.Plan), nil
}
