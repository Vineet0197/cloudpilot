package outbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type RemediationPlanner interface {
	Plan(ctx context.Context, request RemediationPlanningRequest) ([]*remediation.Plan, error)
}

type RemediationPlanningRequest struct {
	Incident      *incident.Incident
	Investigation *investigation.Investigation
	Service       *servicedomain.Profile
	Packs         []*packdomain.Pack
	Evidence      []investigation.Evidence
	Hypotheses    []investigation.Hypothesis
}
