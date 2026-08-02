package outbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
)

type InvestigationRepository interface {
	Save(ctx context.Context, investigation *investigation.Investigation) error
	FindByID(ctx context.Context, id investigation.ID) (*investigation.Investigation, error)
	FindByIncidentID(ctx context.Context, id incident.ID) (*investigation.Investigation, error)
	List(ctx context.Context, filter InvestigationFilter) ([]*investigation.Investigation, error)
	Update(ctx context.Context, investigation *investigation.Investigation) error
}

type InvestigationFilter struct {
	IncidentID  incident.ID
	ServiceID   incident.ServiceID
	Environment incident.Environment
	Status      investigation.Status
	PackID      investigation.PackID
	Limit       int
	Offset      int
}
