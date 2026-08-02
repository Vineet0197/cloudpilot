package demo

import (
	"context"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type ActionExecutor struct{}

var _ outbound.ActionExecutor = (*ActionExecutor)(nil)

func NewActionExecutor() *ActionExecutor {
	return &ActionExecutor{}
}

func (e *ActionExecutor) DryRun(context.Context, outbound.ActionExecutionRequest) (outbound.ActionExecutionResult, error) {
	now := time.Now().UTC()
	return outbound.ActionExecutionResult{
		ActionID:   "act-demo-gitops-patch",
		Status:     remediation.ApprovalPending,
		Message:    "PASS: demo dry-run completed without mutating external systems.",
		ExternalID: "demo-dry-run",
		StartedAt:  now,
		FinishedAt: now,
	}, nil
}

func (e *ActionExecutor) Execute(_ context.Context, request outbound.ActionExecutionRequest) (outbound.ActionExecutionResult, error) {
	now := time.Now().UTC()
	return outbound.ActionExecutionResult{
		ActionID:   request.Action.ID(),
		Status:     remediation.ApprovalExecuted,
		Message:    "EXECUTED: demo action completed in memory; no external system was changed.",
		ExternalID: "demo-execution",
		StartedAt:  now,
		FinishedAt: now,
	}, nil
}
