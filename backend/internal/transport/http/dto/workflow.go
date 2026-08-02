/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package dto

import (
	"time"

	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	workflowdomain "github.com/Vineet0197/cloudpilot/internal/domain/workflow"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
)

func (r ActorRequest) ToStartInvestigationRunCommand(id string) inbound.StartInvestigationRunCommand {
	return inbound.StartInvestigationRunCommand{
		InvestigationID: investigationdomain.ID(id),
		Actor:           r.Actor,
	}
}

type WorkflowRunResponse struct {
	ID              workflowdomain.RunID     `json:"id"`
	InvestigationID investigationdomain.ID   `json:"investigation_id"`
	Actor           string                   `json:"actor"`
	Status          workflowdomain.RunStatus `json:"status"`
	CurrentStep     workflowdomain.Step      `json:"current_step"`
	ReportFileName  string                   `json:"report_file_name,omitempty"`
	Failure         string                   `json:"failure,omitempty"`
	StartedAt       time.Time                `json:"started_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
	CompletedAt     *time.Time               `json:"completed_at,omitempty"`
}

type WorkflowEventResponse struct {
	ID        workflowdomain.EventID     `json:"id"`
	RunID     workflowdomain.RunID       `json:"run_id"`
	Step      workflowdomain.Step        `json:"step"`
	Status    workflowdomain.EventStatus `json:"status"`
	Message   string                     `json:"message"`
	Detail    string                     `json:"detail,omitempty"`
	Attempt   int                        `json:"attempt"`
	CreatedAt time.Time                  `json:"created_at"`
}

func NewWorkflowRunResponse(run *workflowdomain.Run) WorkflowRunResponse {
	return WorkflowRunResponse{
		ID:              run.ID(),
		InvestigationID: run.InvestigationID(),
		Actor:           run.Actor(),
		Status:          run.Status(),
		CurrentStep:     run.CurrentStep(),
		ReportFileName:  run.ReportFileName(),
		Failure:         run.Failure(),
		StartedAt:       run.StartedAt(),
		UpdatedAt:       run.UpdatedAt(),
		CompletedAt:     run.CompletedAt(),
	}
}

func NewWorkflowEventResponse(event workflowdomain.ProgressEvent) WorkflowEventResponse {
	return WorkflowEventResponse{
		ID:        event.ID(),
		RunID:     event.RunID(),
		Step:      event.Step(),
		Status:    event.Status(),
		Message:   event.Message(),
		Detail:    event.Detail(),
		Attempt:   event.Attempt(),
		CreatedAt: event.CreatedAt(),
	}
}

func NewWorkflowEventResponses(events []workflowdomain.ProgressEvent) []WorkflowEventResponse {
	result := make([]WorkflowEventResponse, 0, len(events))
	for _, event := range events {
		result = append(result, NewWorkflowEventResponse(event))
	}
	return result
}
