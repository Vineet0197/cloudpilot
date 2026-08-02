/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package outbound

import (
	"context"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type ActionExecutor interface {
	DryRun(ctx context.Context, request ActionExecutionRequest) (ActionExecutionResult, error)
	Execute(ctx context.Context, request ActionExecutionRequest) (ActionExecutionResult, error)
}

type ActionExecutionRequest struct {
	Service *servicedomain.Profile
	Plan    *remediation.Plan
	Action  remediation.Action
	Actor   string
}

type ActionExecutionResult struct {
	ActionID   remediation.ActionID
	Status     remediation.ApprovalStatus
	Message    string
	ExternalID string
	StartedAt  time.Time
	FinishedAt time.Time
}
