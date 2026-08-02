/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package outbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
)

type IncidentRepository interface {
	Save(ctx context.Context, incident *incident.Incident) error
	FindByID(ctx context.Context, id incident.ID) (*incident.Incident, error)
	List(ctx context.Context, filter IncidentFilter) ([]*incident.Incident, error)
	Update(ctx context.Context, incident *incident.Incident) error
}

type IncidentFilter struct {
	ServiceID   incident.ServiceID
	Environment incident.Environment
	Severity    incident.Severity
	Status      incident.Status
	Limit       int
	Offset      int
}
