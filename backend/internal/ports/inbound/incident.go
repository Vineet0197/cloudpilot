/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package inbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
)

type IncidentUseCase interface {
	CreateIncident(ctx context.Context, command CreateIncidentCommand) (*incident.Incident, error)
	GetIncident(ctx context.Context, query GetIncidentQuery) (*incident.Incident, error)
	ListIncidents(ctx context.Context, query ListIncidentsQuery) ([]*incident.Incident, error)
	UpdateIncidentSeverity(ctx context.Context, command UpdateIncidentSeverityCommand) (*incident.Incident, error)
	CloseIncident(ctx context.Context, command CloseIncidentCommand) (*incident.Incident, error)
	ReopenIncident(ctx context.Context, command ReopenIncidentCommand) (*incident.Incident, error)
}

type CreateIncidentCommand struct {
	ID          incident.ID
	Title       string
	Summary     string
	Source      incident.Source
	Severity    incident.Severity
	ServiceID   incident.ServiceID
	Environment incident.Environment
	TimeWindow  string
}

type GetIncidentQuery struct {
	ID incident.ID
}

type ListIncidentsQuery struct {
	ServiceID   incident.ServiceID
	Environment incident.Environment
	Severity    incident.Severity
	Status      incident.Status
	Limit       int
	Offset      int
}

type UpdateIncidentSeverityCommand struct {
	ID       incident.ID
	Severity incident.Severity
	Actor    string
}

type CloseIncidentCommand struct {
	ID     incident.ID
	Actor  string
	Reason string
}

type ReopenIncidentCommand struct {
	ID     incident.ID
	Actor  string
	Reason string
}
