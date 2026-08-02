/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package incident

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidIncident   = errors.New("invalid incident")
	ErrInvalidTransition = errors.New("invalid incident status transition")
)

type ID string
type ServiceID string
type Environment string
type Source string

type Incident struct {
	id          ID
	title       string
	summary     string
	source      Source
	severity    Severity
	serviceID   ServiceID
	environment Environment
	timeWindow  string
	status      Status
	createdAt   time.Time
	updatedAt   time.Time
}

type NewIncidentParams struct {
	ID          ID
	Title       string
	Summary     string
	Source      Source
	Severity    Severity
	ServiceID   ServiceID
	Environment Environment
	TimeWindow  string
	CreatedAt   time.Time
}

func New(params NewIncidentParams) (*Incident, error) {
	now := params.CreatedAt
	if now.IsZero() {
		now = time.Now().UTC()
	}

	incident := &Incident{
		id:          params.ID,
		title:       strings.TrimSpace(params.Title),
		summary:     strings.TrimSpace(params.Summary),
		source:      Source(strings.TrimSpace(string(params.Source))),
		severity:    params.Severity,
		serviceID:   ServiceID(strings.TrimSpace(string(params.ServiceID))),
		environment: Environment(strings.TrimSpace(string(params.Environment))),
		timeWindow:  strings.TrimSpace(params.TimeWindow),
		status:      StatusOpen,
		createdAt:   now,
		updatedAt:   now,
	}

	if err := incident.Validate(); err != nil {
		return nil, err
	}
	return incident, nil
}

func Rehydrate(snapshot Snapshot) (*Incident, error) {
	incident := &Incident{
		id:          snapshot.ID,
		title:       strings.TrimSpace(snapshot.Title),
		summary:     strings.TrimSpace(snapshot.Summary),
		source:      Source(strings.TrimSpace(string(snapshot.Source))),
		severity:    snapshot.Severity,
		serviceID:   ServiceID(strings.TrimSpace(string(snapshot.ServiceID))),
		environment: Environment(strings.TrimSpace(string(snapshot.Environment))),
		timeWindow:  strings.TrimSpace(snapshot.TimeWindow),
		status:      snapshot.Status,
		createdAt:   snapshot.CreatedAt,
		updatedAt:   snapshot.UpdatedAt,
	}
	if err := incident.Validate(); err != nil {
		return nil, err
	}
	if !incident.status.IsValid() {
		return nil, fmt.Errorf("%w: status %q", ErrInvalidIncident, incident.status)
	}
	return incident, nil
}

type Snapshot struct {
	ID          ID
	Title       string
	Summary     string
	Source      Source
	Severity    Severity
	ServiceID   ServiceID
	Environment Environment
	TimeWindow  string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (i *Incident) Snapshot() Snapshot {
	return Snapshot{
		ID:          i.id,
		Title:       i.title,
		Summary:     i.summary,
		Source:      i.source,
		Severity:    i.severity,
		ServiceID:   i.serviceID,
		Environment: i.environment,
		TimeWindow:  i.timeWindow,
		Status:      i.status,
		CreatedAt:   i.createdAt,
		UpdatedAt:   i.updatedAt,
	}
}

func (i *Incident) Validate() error {
	if strings.TrimSpace(string(i.id)) == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidIncident)
	}
	if i.title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidIncident)
	}
	if i.summary == "" {
		return fmt.Errorf("%w: summary is required", ErrInvalidIncident)
	}
	if strings.TrimSpace(string(i.source)) == "" {
		return fmt.Errorf("%w: source is required", ErrInvalidIncident)
	}
	if !i.severity.IsValid() {
		return fmt.Errorf("%w: severity %q", ErrInvalidIncident, i.severity)
	}
	if strings.TrimSpace(string(i.serviceID)) == "" {
		return fmt.Errorf("%w: service id is required", ErrInvalidIncident)
	}
	if strings.TrimSpace(string(i.environment)) == "" {
		return fmt.Errorf("%w: environment is required", ErrInvalidIncident)
	}
	if i.timeWindow == "" {
		return fmt.Errorf("%w: time window is required", ErrInvalidIncident)
	}
	if !i.status.IsValid() {
		return fmt.Errorf("%w: status %q", ErrInvalidIncident, i.status)
	}
	if i.createdAt.IsZero() {
		return fmt.Errorf("%w: created at is required", ErrInvalidIncident)
	}
	if i.updatedAt.IsZero() {
		return fmt.Errorf("%w: updated at is required", ErrInvalidIncident)
	}
	if i.updatedAt.Before(i.createdAt) {
		return fmt.Errorf("%w: updated at cannot be before created at", ErrInvalidIncident)
	}
	return nil
}

func (i *Incident) StartInvestigation(at time.Time) error {
	return i.transitionTo(StatusInvestigating, at)
}

func (i *Incident) AwaitApproval(at time.Time) error {
	return i.transitionTo(StatusAwaitingApproval, at)
}

func (i *Incident) Resolve(at time.Time) error {
	return i.transitionTo(StatusResolved, at)
}

func (i *Incident) Close(at time.Time) error {
	return i.transitionTo(StatusClosed, at)
}

func (i *Incident) Reopen(at time.Time) error {
	return i.transitionTo(StatusOpen, at)
}

func (i *Incident) ChangeSeverity(severity Severity, at time.Time) error {
	if !severity.IsValid() {
		return fmt.Errorf("%w: severity %q", ErrInvalidIncident, severity)
	}
	i.severity = severity
	i.touch(at)
	return nil
}

func (i *Incident) UpdateSummary(summary string, at time.Time) error {
	summary = strings.TrimSpace(summary)
	if summary == "" {
		return fmt.Errorf("%w: summary is required", ErrInvalidIncident)
	}
	i.summary = summary
	i.touch(at)
	return nil
}

func (i *Incident) transitionTo(next Status, at time.Time) error {
	if !i.status.CanTransitionTo(next) {
		return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, i.status, next)
	}
	i.status = next
	i.touch(at)
	return nil
}

func (i *Incident) touch(at time.Time) {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	i.updatedAt = at
}

func (i *Incident) ID() ID {
	return i.id
}

func (i *Incident) Title() string {
	return i.title
}

func (i *Incident) Summary() string {
	return i.summary
}

func (i *Incident) Source() Source {
	return i.source
}

func (i *Incident) Severity() Severity {
	return i.severity
}

func (i *Incident) ServiceID() ServiceID {
	return i.serviceID
}

func (i *Incident) Environment() Environment {
	return i.environment
}

func (i *Incident) TimeWindow() string {
	return i.timeWindow
}

func (i *Incident) Status() Status {
	return i.status
}

func (i *Incident) CreatedAt() time.Time {
	return i.createdAt
}

func (i *Incident) UpdatedAt() time.Time {
	return i.updatedAt
}
