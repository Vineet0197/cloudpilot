/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package workflow

import (
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	workflowdomain "github.com/Vineet0197/cloudpilot/internal/domain/workflow"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
)

type Dependencies struct {
	Runs           outbound.WorkflowRunRepository
	Events         outbound.ProgressEventRepository
	Investigations inbound.InvestigationUseCase
	Remediations   inbound.RemediationUseCase
	Reports        inbound.ReportUseCase
	Clock          clock.Clock
	IDs            ids.Generator
	Policy         workflowdomain.Policy
	Logger         logger.Logger
}
