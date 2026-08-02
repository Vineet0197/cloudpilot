package outbound

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
)

type investigationRepositoryStub struct{}

func (investigationRepositoryStub) Save(context.Context, *investigation.Investigation) error {
	return nil
}

func (investigationRepositoryStub) FindByID(context.Context, investigation.ID) (*investigation.Investigation, error) {
	return nil, nil
}

func (investigationRepositoryStub) FindByIncidentID(context.Context, incident.ID) (*investigation.Investigation, error) {
	return nil, nil
}

func (investigationRepositoryStub) List(context.Context, InvestigationFilter) ([]*investigation.Investigation, error) {
	return nil, nil
}

func (investigationRepositoryStub) Update(context.Context, *investigation.Investigation) error {
	return nil
}

func TestInvestigationRepositoryContract(t *testing.T) {
	var _ InvestigationRepository = investigationRepositoryStub{}
}
