/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package remediation

import (
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
)

type Dependencies struct {
	Incidents      outbound.IncidentRepository
	Investigations outbound.InvestigationRepository
	Remediations   outbound.RemediationRepository
	Services       outbound.ServiceCatalog
	Packs          outbound.PackRegistry
	Policies       outbound.PolicyRepository
	Planner        outbound.RemediationPlanner
	Evaluator      outbound.PolicyEvaluator
	Executor       outbound.ActionExecutor
	Clock          clock.Clock
	Logger         logger.Logger
}
