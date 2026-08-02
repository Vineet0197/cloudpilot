/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package investigation

import (
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
)

type Dependencies struct {
	Incidents      outbound.IncidentRepository
	Investigations outbound.InvestigationRepository
	Services       outbound.ServiceCatalog
	Packs          outbound.PackRegistry
	Collectors     []outbound.EvidenceCollector
	Ranker         outbound.HypothesisRanker
	Clock          clock.Clock
	IDs            ids.Generator
	Logger         logger.Logger
}
