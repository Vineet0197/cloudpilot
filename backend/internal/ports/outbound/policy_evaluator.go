package outbound

import (
	"context"

	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type PolicyEvaluator interface {
	Evaluate(ctx context.Context, request PolicyEvaluationRequest) (policydomain.Evaluation, error)
}

type PolicyEvaluationRequest struct {
	PolicySet *policydomain.Set
	Service   *servicedomain.Profile
	Plan      *remediation.Plan
	Action    remediation.Action
}
