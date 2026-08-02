/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package report

import (
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type Dependencies struct {
	Incidents      outbound.IncidentRepository
	Investigations outbound.InvestigationRepository
	Remediations   outbound.RemediationRepository
	Logger         logger.Logger
}
