/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package inbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
)

type RemediationUseCase interface {
	ListRemediations(ctx context.Context, query ListRemediationsQuery) ([]*remediation.Plan, error)
	ProposeRemediation(ctx context.Context, command ProposeRemediationCommand) ([]*remediation.Plan, error)
	ApproveAction(ctx context.Context, command ApproveActionCommand) (remediation.Action, error)
	RejectAction(ctx context.Context, command RejectActionCommand) (remediation.Action, error)
	DryRunAction(ctx context.Context, command DryRunActionCommand) (ActionResult, error)
	ExecuteAction(ctx context.Context, command ExecuteActionCommand) (ActionResult, error)
}

type ListRemediationsQuery struct {
	InvestigationID investigation.ID
}

type ProposeRemediationCommand struct {
	InvestigationID investigation.ID
	Actor           string
}

type ApproveActionCommand struct {
	ActionID remediation.ActionID
	Actor    string
}

type RejectActionCommand struct {
	ActionID remediation.ActionID
	Actor    string
	Reason   string
}

type DryRunActionCommand struct {
	ActionID remediation.ActionID
	Actor    string
}

type ExecuteActionCommand struct {
	ActionID remediation.ActionID
	Actor    string
}

type ActionResult struct {
	ActionID   remediation.ActionID
	Status     remediation.ApprovalStatus
	Message    string
	ExternalID string
}
