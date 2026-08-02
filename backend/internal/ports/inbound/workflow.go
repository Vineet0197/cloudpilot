/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package inbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/domain/workflow"
)

type WorkflowUseCase interface {
	StartInvestigationRun(ctx context.Context, command StartInvestigationRunCommand) (*workflow.Run, error)
	GetLatestRun(ctx context.Context, query GetWorkflowRunQuery) (*workflow.Run, error)
	ListProgressEvents(ctx context.Context, query ListProgressEventsQuery) ([]workflow.ProgressEvent, error)
	SubscribeProgressEvents(ctx context.Context, query ListProgressEventsQuery) (<-chan workflow.ProgressEvent, func(), error)
}

type StartInvestigationRunCommand struct {
	InvestigationID investigation.ID
	Actor           string
}

type GetWorkflowRunQuery struct {
	InvestigationID investigation.ID
}

type ListProgressEventsQuery struct {
	InvestigationID investigation.ID
	RunID           workflow.RunID
}
