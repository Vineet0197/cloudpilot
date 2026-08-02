/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package outbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type EvidenceCollector interface {
	Name() string
	Supports(ctx context.Context, request EvidenceCollectionRequest) bool
	Collect(ctx context.Context, request EvidenceCollectionRequest) ([]investigation.Evidence, error)
}

type EvidenceCollectionRequest struct {
	IncidentID      incident.ID
	InvestigationID investigation.ID
	Service         *servicedomain.Profile
	Packs           []*packdomain.Pack
	TimeWindow      string
	Signals         map[string]string
}
