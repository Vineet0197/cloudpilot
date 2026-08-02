/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package workflow

import (
	"fmt"
	"strings"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
)

type RunID string
type EventID string
type Step string
type RunStatus string
type EventStatus string

const (
	StepCollectEvidence     Step        = "collect_evidence"
	StepRankHypotheses      Step        = "rank_hypotheses"
	StepProposeRemediation  Step        = "propose_remediation"
	StepAwaitApproval       Step        = "await_approval"
	StepReportReady         Step        = "report_ready"
	StepWorkflowCompleted   Step        = "workflow_completed"
	StepWorkflowFailed      Step        = "workflow_failed"
	RunStatusRunning        RunStatus   = "running"
	RunStatusAwaitingReview RunStatus   = "awaiting_review"
	RunStatusCompleted      RunStatus   = "completed"
	RunStatusFailed         RunStatus   = "failed"
	EventStatusStarted      EventStatus = "started"
	EventStatusRetrying     EventStatus = "retrying"
	EventStatusCompleted    EventStatus = "completed"
	EventStatusFailed       EventStatus = "failed"
	EventStatusInfo         EventStatus = "info"
)

type Run struct {
	id              RunID
	investigationID investigation.ID
	actor           string
	status          RunStatus
	currentStep     Step
	reportFileName  string
	failure         string
	startedAt       time.Time
	updatedAt       time.Time
	completedAt     *time.Time
}

type RunSnapshot struct {
	ID              RunID            `json:"id"`
	InvestigationID investigation.ID `json:"investigation_id"`
	Actor           string           `json:"actor"`
	Status          RunStatus        `json:"status"`
	CurrentStep     Step             `json:"current_step"`
	ReportFileName  string           `json:"report_file_name,omitempty"`
	Failure         string           `json:"failure,omitempty"`
	StartedAt       time.Time        `json:"started_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	CompletedAt     *time.Time       `json:"completed_at,omitempty"`
}

type NewRunParams struct {
	ID              RunID
	InvestigationID investigation.ID
	Actor           string
	StartedAt       time.Time
}

func NewRun(params NewRunParams) (*Run, error) {
	startedAt := params.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}
	run := &Run{
		id:              params.ID,
		investigationID: params.InvestigationID,
		actor:           strings.TrimSpace(params.Actor),
		status:          RunStatusRunning,
		currentStep:     StepCollectEvidence,
		startedAt:       startedAt,
		updatedAt:       startedAt,
	}
	if err := run.Validate(); err != nil {
		return nil, err
	}
	return run, nil
}

func RehydrateRun(snapshot RunSnapshot) (*Run, error) {
	run := &Run{
		id:              snapshot.ID,
		investigationID: snapshot.InvestigationID,
		actor:           strings.TrimSpace(snapshot.Actor),
		status:          snapshot.Status,
		currentStep:     snapshot.CurrentStep,
		reportFileName:  strings.TrimSpace(snapshot.ReportFileName),
		failure:         strings.TrimSpace(snapshot.Failure),
		startedAt:       snapshot.StartedAt,
		updatedAt:       snapshot.UpdatedAt,
		completedAt:     snapshot.CompletedAt,
	}
	if err := run.Validate(); err != nil {
		return nil, err
	}
	return run, nil
}

func (r *Run) Validate() error {
	if strings.TrimSpace(string(r.id)) == "" {
		return fmt.Errorf("%w: run id is required", ErrInvalidWorkflow)
	}
	if strings.TrimSpace(string(r.investigationID)) == "" {
		return fmt.Errorf("%w: investigation id is required", ErrInvalidWorkflow)
	}
	if strings.TrimSpace(r.actor) == "" {
		return fmt.Errorf("%w: actor is required", ErrInvalidWorkflow)
	}
	if !r.status.IsValid() {
		return fmt.Errorf("%w: invalid run status %q", ErrInvalidWorkflow, r.status)
	}
	if strings.TrimSpace(string(r.currentStep)) == "" {
		return fmt.Errorf("%w: current step is required", ErrInvalidWorkflow)
	}
	if r.startedAt.IsZero() || r.updatedAt.IsZero() {
		return fmt.Errorf("%w: run timestamps are required", ErrInvalidWorkflow)
	}
	return nil
}

func (r *Run) Advance(step Step, at time.Time) {
	r.currentStep = step
	r.updatedAt = at
}

func (r *Run) AwaitReview(at time.Time) {
	r.status = RunStatusAwaitingReview
	r.currentStep = StepAwaitApproval
	r.updatedAt = at
}

func (r *Run) Complete(reportFileName string, at time.Time) {
	r.status = RunStatusCompleted
	r.currentStep = StepReportReady
	r.reportFileName = strings.TrimSpace(reportFileName)
	r.updatedAt = at
	r.completedAt = &at
}

func (r *Run) Fail(message string, at time.Time) {
	r.status = RunStatusFailed
	r.currentStep = StepWorkflowFailed
	r.failure = strings.TrimSpace(message)
	r.updatedAt = at
	r.completedAt = &at
}

func (r *Run) Snapshot() RunSnapshot {
	return RunSnapshot{
		ID:              r.id,
		InvestigationID: r.investigationID,
		Actor:           r.actor,
		Status:          r.status,
		CurrentStep:     r.currentStep,
		ReportFileName:  r.reportFileName,
		Failure:         r.failure,
		StartedAt:       r.startedAt,
		UpdatedAt:       r.updatedAt,
		CompletedAt:     r.completedAt,
	}
}

func (s RunStatus) IsValid() bool {
	switch s {
	case RunStatusRunning, RunStatusAwaitingReview, RunStatusCompleted, RunStatusFailed:
		return true
	default:
		return false
	}
}

func (s RunStatus) IsTerminal() bool {
	return s == RunStatusCompleted || s == RunStatusFailed
}

func (r *Run) ID() RunID                         { return r.id }
func (r *Run) InvestigationID() investigation.ID { return r.investigationID }
func (r *Run) Actor() string                     { return r.actor }
func (r *Run) Status() RunStatus                 { return r.status }
func (r *Run) CurrentStep() Step                 { return r.currentStep }
func (r *Run) ReportFileName() string            { return r.reportFileName }
func (r *Run) Failure() string                   { return r.failure }
func (r *Run) StartedAt() time.Time              { return r.startedAt }
func (r *Run) UpdatedAt() time.Time              { return r.updatedAt }
func (r *Run) CompletedAt() *time.Time           { return r.completedAt }
