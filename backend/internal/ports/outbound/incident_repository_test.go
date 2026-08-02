package outbound

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
)

type incidentRepositoryStub struct{}

func (incidentRepositoryStub) Save(context.Context, *incident.Incident) error {
	return nil
}

func (incidentRepositoryStub) FindByID(context.Context, incident.ID) (*incident.Incident, error) {
	return nil, nil
}

func (incidentRepositoryStub) List(context.Context, IncidentFilter) ([]*incident.Incident, error) {
	return nil, nil
}

func (incidentRepositoryStub) Update(context.Context, *incident.Incident) error {
	return nil
}

func TestIncidentRepositoryContract(t *testing.T) {
	var _ IncidentRepository = incidentRepositoryStub{}
}
