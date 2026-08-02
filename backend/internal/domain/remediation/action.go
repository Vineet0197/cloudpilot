/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package remediation

import (
	"fmt"
	"strings"
	"time"
)

type ActionID string
type ActionType string
type ApprovalStatus string

const (
	ActionTypeDryRun      ActionType = "dry_run"
	ActionTypeGitOpsPatch ActionType = "gitops_patch"
	ActionTypeKubernetes  ActionType = "kubernetes"
	ActionTypeRunbook     ActionType = "runbook"

	ApprovalPending  ApprovalStatus = "pending"
	ApprovalApproved ApprovalStatus = "approved"
	ApprovalRejected ApprovalStatus = "rejected"
	ApprovalExecuted ApprovalStatus = "executed"
	ApprovalFailed   ApprovalStatus = "failed"
)

type Action struct {
	id             ActionID
	remediationID  ID
	actionType     ActionType
	target         string
	payload        map[string]any
	dryRunResult   string
	approvalStatus ApprovalStatus
	result         string
	approvedBy     string
	approvedAt     *time.Time
	executedAt     *time.Time
}

type NewActionParams struct {
	ID            ActionID
	RemediationID ID
	Type          ActionType
	Target        string
	Payload       map[string]any
	DryRunResult  string
}

func NewAction(params NewActionParams) (Action, error) {
	action := Action{
		id:             params.ID,
		remediationID:  params.RemediationID,
		actionType:     params.Type,
		target:         strings.TrimSpace(params.Target),
		payload:        cloneMap(params.Payload),
		dryRunResult:   strings.TrimSpace(params.DryRunResult),
		approvalStatus: ApprovalPending,
	}
	if err := action.Validate(); err != nil {
		return Action{}, err
	}
	return action, nil
}

func (a Action) Validate() error {
	if strings.TrimSpace(string(a.id)) == "" {
		return fmt.Errorf("%w: action id is required", ErrInvalidRemediation)
	}
	if strings.TrimSpace(string(a.remediationID)) == "" {
		return fmt.Errorf("%w: action remediation id is required", ErrInvalidRemediation)
	}
	if !a.actionType.IsValid() {
		return fmt.Errorf("%w: action type %q", ErrInvalidRemediation, a.actionType)
	}
	if a.target == "" {
		return fmt.Errorf("%w: action target is required", ErrInvalidRemediation)
	}
	if !a.approvalStatus.IsValid() {
		return fmt.Errorf("%w: approval status %q", ErrInvalidRemediation, a.approvalStatus)
	}
	return nil
}

func (a *Action) Approve(approvedBy string, at time.Time) error {
	approvedBy = strings.TrimSpace(approvedBy)
	if approvedBy == "" {
		return fmt.Errorf("%w: approved by is required", ErrInvalidRemediation)
	}
	if a.approvalStatus != ApprovalPending {
		return fmt.Errorf("%w: cannot approve action in %s state", ErrInvalidActionTransition, a.approvalStatus)
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	a.approvalStatus = ApprovalApproved
	a.approvedBy = approvedBy
	a.approvedAt = &at
	return nil
}

func (a *Action) Reject(reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return fmt.Errorf("%w: rejection reason is required", ErrInvalidRemediation)
	}
	if a.approvalStatus != ApprovalPending {
		return fmt.Errorf("%w: cannot reject action in %s state", ErrInvalidActionTransition, a.approvalStatus)
	}
	a.approvalStatus = ApprovalRejected
	a.result = reason
	return nil
}

func (a *Action) MarkExecuted(result string, at time.Time) error {
	result = strings.TrimSpace(result)
	if result == "" {
		return fmt.Errorf("%w: execution result is required", ErrInvalidRemediation)
	}
	if a.approvalStatus != ApprovalApproved {
		return fmt.Errorf("%w: cannot execute action in %s state", ErrInvalidActionTransition, a.approvalStatus)
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	a.approvalStatus = ApprovalExecuted
	a.result = result
	a.executedAt = &at
	return nil
}

func (a *Action) MarkFailed(result string, at time.Time) error {
	result = strings.TrimSpace(result)
	if result == "" {
		return fmt.Errorf("%w: failure result is required", ErrInvalidRemediation)
	}
	if a.approvalStatus != ApprovalApproved {
		return fmt.Errorf("%w: cannot fail action in %s state", ErrInvalidActionTransition, a.approvalStatus)
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	a.approvalStatus = ApprovalFailed
	a.result = result
	a.executedAt = &at
	return nil
}

func (t ActionType) IsValid() bool {
	switch t {
	case ActionTypeDryRun, ActionTypeGitOpsPatch, ActionTypeKubernetes, ActionTypeRunbook:
		return true
	default:
		return false
	}
}

func (s ApprovalStatus) IsValid() bool {
	switch s {
	case ApprovalPending, ApprovalApproved, ApprovalRejected, ApprovalExecuted, ApprovalFailed:
		return true
	default:
		return false
	}
}

func (a Action) ID() ActionID                   { return a.id }
func (a Action) RemediationID() ID              { return a.remediationID }
func (a Action) Type() ActionType               { return a.actionType }
func (a Action) Target() string                 { return a.target }
func (a Action) Payload() map[string]any        { return cloneMap(a.payload) }
func (a Action) DryRunResult() string           { return a.dryRunResult }
func (a Action) ApprovalStatus() ApprovalStatus { return a.approvalStatus }
func (a Action) Result() string                 { return a.result }
func (a Action) ApprovedBy() string             { return a.approvedBy }
func (a Action) ApprovedAt() *time.Time         { return a.approvedAt }
func (a Action) ExecutedAt() *time.Time         { return a.executedAt }

func cloneMap(source map[string]any) map[string]any {
	if source == nil {
		return map[string]any{}
	}
	result := make(map[string]any, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}
