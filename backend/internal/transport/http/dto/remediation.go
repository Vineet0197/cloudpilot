/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package dto

import (
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
)

type RejectActionRequest struct {
	Actor  string `json:"actor"`
	Reason string `json:"reason"`
}

func (r ActorRequest) ToProposeRemediationCommand(id string) inbound.ProposeRemediationCommand {
	return inbound.ProposeRemediationCommand{
		InvestigationID: investigationdomain.ID(id),
		Actor:           r.Actor,
	}
}

func (r ActorRequest) ToApproveActionCommand(id string) inbound.ApproveActionCommand {
	return inbound.ApproveActionCommand{
		ActionID: remediationdomain.ActionID(id),
		Actor:    r.Actor,
	}
}

func (r RejectActionRequest) ToRejectActionCommand(id string) inbound.RejectActionCommand {
	return inbound.RejectActionCommand{
		ActionID: remediationdomain.ActionID(id),
		Actor:    r.Actor,
		Reason:   r.Reason,
	}
}

func (r ActorRequest) ToDryRunActionCommand(id string) inbound.DryRunActionCommand {
	return inbound.DryRunActionCommand{
		ActionID: remediationdomain.ActionID(id),
		Actor:    r.Actor,
	}
}

func (r ActorRequest) ToExecuteActionCommand(id string) inbound.ExecuteActionCommand {
	return inbound.ExecuteActionCommand{
		ActionID: remediationdomain.ActionID(id),
		Actor:    r.Actor,
	}
}

type PlanResponse struct {
	ID               remediationdomain.ID   `json:"id"`
	Title            string                 `json:"title"`
	Risk             remediationdomain.Risk `json:"risk"`
	BlastRadius      string                 `json:"blast_radius"`
	Steps            []string               `json:"steps"`
	Rollback         string                 `json:"rollback"`
	RequiresApproval bool                   `json:"requires_approval"`
	Actions          []ActionResponse       `json:"actions"`
}

type ActionResponse struct {
	ID             remediationdomain.ActionID       `json:"id"`
	RemediationID  remediationdomain.ID             `json:"remediation_id"`
	Type           remediationdomain.ActionType     `json:"type"`
	Target         string                           `json:"target"`
	Payload        map[string]any                   `json:"payload"`
	DryRunResult   string                           `json:"dry_run_result"`
	ApprovalStatus remediationdomain.ApprovalStatus `json:"approval_status"`
	Result         string                           `json:"result"`
	ApprovedBy     string                           `json:"approved_by"`
	ApprovedAt     any                              `json:"approved_at,omitempty"`
	ExecutedAt     any                              `json:"executed_at,omitempty"`
}

type ActionResultResponse struct {
	ActionID   remediationdomain.ActionID       `json:"action_id"`
	Status     remediationdomain.ApprovalStatus `json:"status"`
	Message    string                           `json:"message"`
	ExternalID string                           `json:"external_id"`
}

func NewPlanResponse(plan *remediationdomain.Plan) PlanResponse {
	actions := plan.Actions()
	actionResponses := make([]ActionResponse, 0, len(actions))
	for _, action := range actions {
		actionResponses = append(actionResponses, NewActionResponse(action))
	}
	return PlanResponse{
		ID:               plan.ID(),
		Title:            plan.Title(),
		Risk:             plan.Risk(),
		BlastRadius:      plan.BlastRadius(),
		Steps:            plan.Steps(),
		Rollback:         plan.Rollback(),
		RequiresApproval: plan.RequiresApproval(),
		Actions:          actionResponses,
	}
}

func NewPlanResponses(plans []*remediationdomain.Plan) []PlanResponse {
	result := make([]PlanResponse, 0, len(plans))
	for _, plan := range plans {
		result = append(result, NewPlanResponse(plan))
	}
	return result
}

func NewActionResponse(action remediationdomain.Action) ActionResponse {
	return ActionResponse{
		ID:             action.ID(),
		RemediationID:  action.RemediationID(),
		Type:           action.Type(),
		Target:         action.Target(),
		Payload:        action.Payload(),
		DryRunResult:   action.DryRunResult(),
		ApprovalStatus: action.ApprovalStatus(),
		Result:         action.Result(),
		ApprovedBy:     action.ApprovedBy(),
		ApprovedAt:     action.ApprovedAt(),
		ExecutedAt:     action.ExecutedAt(),
	}
}

func NewActionResultResponse(result inbound.ActionResult) ActionResultResponse {
	return ActionResultResponse{
		ActionID:   result.ActionID,
		Status:     result.Status,
		Message:    result.Message,
		ExternalID: result.ExternalID,
	}
}
