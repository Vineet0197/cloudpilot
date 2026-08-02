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
)

type ProgressEvent struct {
	id        EventID
	runID     RunID
	step      Step
	status    EventStatus
	message   string
	detail    string
	attempt   int
	createdAt time.Time
}

type ProgressEventSnapshot struct {
	ID        EventID     `json:"id"`
	RunID     RunID       `json:"run_id"`
	Step      Step        `json:"step"`
	Status    EventStatus `json:"status"`
	Message   string      `json:"message"`
	Detail    string      `json:"detail,omitempty"`
	Attempt   int         `json:"attempt"`
	CreatedAt time.Time   `json:"created_at"`
}

type NewProgressEventParams struct {
	ID        EventID
	RunID     RunID
	Step      Step
	Status    EventStatus
	Message   string
	Detail    string
	Attempt   int
	CreatedAt time.Time
}

func NewProgressEvent(params NewProgressEventParams) (ProgressEvent, error) {
	createdAt := params.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	event := ProgressEvent{
		id:        params.ID,
		runID:     params.RunID,
		step:      params.Step,
		status:    params.Status,
		message:   strings.TrimSpace(params.Message),
		detail:    strings.TrimSpace(params.Detail),
		attempt:   params.Attempt,
		createdAt: createdAt,
	}
	if event.attempt <= 0 {
		event.attempt = 1
	}
	if err := event.Validate(); err != nil {
		return ProgressEvent{}, err
	}
	return event, nil
}

func RehydrateProgressEvent(snapshot ProgressEventSnapshot) (ProgressEvent, error) {
	return NewProgressEvent(NewProgressEventParams{
		ID:        snapshot.ID,
		RunID:     snapshot.RunID,
		Step:      snapshot.Step,
		Status:    snapshot.Status,
		Message:   snapshot.Message,
		Detail:    snapshot.Detail,
		Attempt:   snapshot.Attempt,
		CreatedAt: snapshot.CreatedAt,
	})
}

func (e ProgressEvent) Validate() error {
	if strings.TrimSpace(string(e.id)) == "" {
		return fmt.Errorf("%w: event id is required", ErrInvalidWorkflow)
	}
	if strings.TrimSpace(string(e.runID)) == "" {
		return fmt.Errorf("%w: run id is required", ErrInvalidWorkflow)
	}
	if strings.TrimSpace(string(e.step)) == "" {
		return fmt.Errorf("%w: event step is required", ErrInvalidWorkflow)
	}
	if !e.status.IsValid() {
		return fmt.Errorf("%w: invalid event status %q", ErrInvalidWorkflow, e.status)
	}
	if e.message == "" {
		return fmt.Errorf("%w: event message is required", ErrInvalidWorkflow)
	}
	if e.attempt <= 0 {
		return fmt.Errorf("%w: event attempt must be positive", ErrInvalidWorkflow)
	}
	if e.createdAt.IsZero() {
		return fmt.Errorf("%w: event timestamp is required", ErrInvalidWorkflow)
	}
	return nil
}

func (s EventStatus) IsValid() bool {
	switch s {
	case EventStatusStarted, EventStatusRetrying, EventStatusCompleted, EventStatusFailed, EventStatusInfo:
		return true
	default:
		return false
	}
}

func (e ProgressEvent) Snapshot() ProgressEventSnapshot {
	return ProgressEventSnapshot{
		ID:        e.id,
		RunID:     e.runID,
		Step:      e.step,
		Status:    e.status,
		Message:   e.message,
		Detail:    e.detail,
		Attempt:   e.attempt,
		CreatedAt: e.createdAt,
	}
}

func (e ProgressEvent) ID() EventID          { return e.id }
func (e ProgressEvent) RunID() RunID         { return e.runID }
func (e ProgressEvent) Step() Step           { return e.step }
func (e ProgressEvent) Status() EventStatus  { return e.status }
func (e ProgressEvent) Message() string      { return e.message }
func (e ProgressEvent) Detail() string       { return e.detail }
func (e ProgressEvent) Attempt() int         { return e.attempt }
func (e ProgressEvent) CreatedAt() time.Time { return e.createdAt }
