package inbound

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
)

type investigationUseCaseStub struct{}

func (investigationUseCaseStub) StartInvestigation(context.Context, StartInvestigationCommand) (*investigation.Investigation, error) {
	return nil, nil
}

func (investigationUseCaseStub) GetInvestigation(context.Context, GetInvestigationQuery) (*investigation.Investigation, error) {
	return nil, nil
}

func (investigationUseCaseStub) GetInvestigationByIncident(context.Context, GetInvestigationByIncidentQuery) (*investigation.Investigation, error) {
	return nil, nil
}

func (investigationUseCaseStub) ListInvestigations(context.Context, ListInvestigationsQuery) ([]*investigation.Investigation, error) {
	return nil, nil
}

func (investigationUseCaseStub) CollectEvidence(context.Context, CollectEvidenceCommand) (*investigation.Investigation, error) {
	return nil, nil
}

func (investigationUseCaseStub) RankHypotheses(context.Context, RankHypothesesCommand) (*investigation.Investigation, error) {
	return nil, nil
}

func TestInvestigationUseCaseContract(t *testing.T) {
	var _ InvestigationUseCase = investigationUseCaseStub{}
	_ = ListInvestigationsQuery{IncidentID: incident.ID("inc-1")}
}
