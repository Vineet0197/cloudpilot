/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package outbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/domain/workflow"
)

type WorkflowRunRepository interface {
	Save(ctx context.Context, run *workflow.Run) error
	Update(ctx context.Context, run *workflow.Run) error
	FindByID(ctx context.Context, id workflow.RunID) (*workflow.Run, error)
	FindLatestByInvestigationID(ctx context.Context, id investigation.ID) (*workflow.Run, error)
}

type ProgressEventRepository interface {
	Append(ctx context.Context, event workflow.ProgressEvent) error
	ListByRunID(ctx context.Context, runID workflow.RunID) ([]workflow.ProgressEvent, error)
	Subscribe(ctx context.Context, runID workflow.RunID) (<-chan workflow.ProgressEvent, func(), error)
}
