package inbound

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
)

type incidentUseCaseStub struct{}

func (incidentUseCaseStub) CreateIncident(context.Context, CreateIncidentCommand) (*incident.Incident, error) {
	return nil, nil
}

func (incidentUseCaseStub) GetIncident(context.Context, GetIncidentQuery) (*incident.Incident, error) {
	return nil, nil
}

func (incidentUseCaseStub) ListIncidents(context.Context, ListIncidentsQuery) ([]*incident.Incident, error) {
	return nil, nil
}

func (incidentUseCaseStub) UpdateIncidentSeverity(context.Context, UpdateIncidentSeverityCommand) (*incident.Incident, error) {
	return nil, nil
}

func (incidentUseCaseStub) CloseIncident(context.Context, CloseIncidentCommand) (*incident.Incident, error) {
	return nil, nil
}

func (incidentUseCaseStub) ReopenIncident(context.Context, ReopenIncidentCommand) (*incident.Incident, error) {
	return nil, nil
}

func TestIncidentUseCaseContract(t *testing.T) {
	var _ IncidentUseCase = incidentUseCaseStub{}
}
