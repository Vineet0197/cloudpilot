/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package inbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type InvestigationUseCase interface {
	StartInvestigation(ctx context.Context, command StartInvestigationCommand) (*investigation.Investigation, error)
	GetInvestigation(ctx context.Context, query GetInvestigationQuery) (*investigation.Investigation, error)
	GetInvestigationByIncident(ctx context.Context, query GetInvestigationByIncidentQuery) (*investigation.Investigation, error)
	ListInvestigations(ctx context.Context, query ListInvestigationsQuery) ([]*investigation.Investigation, error)
	CollectEvidence(ctx context.Context, command CollectEvidenceCommand) (*investigation.Investigation, error)
	RankHypotheses(ctx context.Context, command RankHypothesesCommand) (*investigation.Investigation, error)
}

type StartInvestigationCommand struct {
	ID          investigation.ID
	IncidentID  incident.ID
	ServiceID   servicedomain.ID
	Environment servicedomain.Environment
	PackIDs     []investigation.PackID
	StartedBy   string
}

type GetInvestigationQuery struct {
	ID investigation.ID
}

type GetInvestigationByIncidentQuery struct {
	IncidentID incident.ID
}

type ListInvestigationsQuery struct {
	IncidentID  incident.ID
	ServiceID   incident.ServiceID
	Environment incident.Environment
	Status      investigation.Status
	PackID      investigation.PackID
	Limit       int
	Offset      int
}

type CollectEvidenceCommand struct {
	InvestigationID investigation.ID
	Actor           string
}

type RankHypothesesCommand struct {
	InvestigationID investigation.ID
	Actor           string
}
