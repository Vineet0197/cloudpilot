/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package investigation

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
)

var (
	ErrInvalidInvestigation = errors.New("invalid investigation")
	ErrInvalidTransition    = errors.New("invalid investigation status transition")
	ErrDuplicateEvidence    = errors.New("duplicate evidence")
	ErrDuplicateHypothesis  = errors.New("duplicate hypothesis")
)

type ID string
type StepID string
type PackID string

type Status string

const (
	StatusPending          Status = "pending"
	StatusRunning          Status = "running"
	StatusAwaitingApproval Status = "awaiting_approval"
	StatusCompleted        Status = "completed"
	StatusFailed           Status = "failed"
)

type StepStatus string

const (
	StepPending  StepStatus = "pending"
	StepRunning  StepStatus = "running"
	StepComplete StepStatus = "complete"
	StepFailed   StepStatus = "failed"
)

type Investigation struct {
	id          ID
	incidentID  incidentdomain.ID
	serviceID   incidentdomain.ServiceID
	environment incidentdomain.Environment
	packIDs     []PackID
	status      Status
	currentStep string
	startedBy   string
	timeline    []TimelineEvent
	evidence    []Evidence
	hypotheses  []Hypothesis
	startedAt   time.Time
	updatedAt   time.Time
	completedAt *time.Time
	failure     string
}

type NewInvestigationParams struct {
	ID          ID
	IncidentID  incidentdomain.ID
	ServiceID   incidentdomain.ServiceID
	Environment incidentdomain.Environment
	PackIDs     []PackID
	StartedBy   string
	StartedAt   time.Time
}

func New(params NewInvestigationParams) (*Investigation, error) {
	startedAt := params.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}
	investigation := &Investigation{
		id:          params.ID,
		incidentID:  params.IncidentID,
		serviceID:   params.ServiceID,
		environment: params.Environment,
		packIDs:     uniquePackIDs(params.PackIDs),
		status:      StatusPending,
		currentStep: "ready",
		startedBy:   strings.TrimSpace(params.StartedBy),
		timeline:    []TimelineEvent{},
		evidence:    []Evidence{},
		hypotheses:  []Hypothesis{},
		startedAt:   startedAt,
		updatedAt:   startedAt,
	}
	if err := investigation.Validate(); err != nil {
		return nil, err
	}
	return investigation, nil
}

func Rehydrate(snapshot Snapshot) (*Investigation, error) {
	investigation := &Investigation{
		id:          snapshot.ID,
		incidentID:  snapshot.IncidentID,
		serviceID:   snapshot.ServiceID,
		environment: snapshot.Environment,
		packIDs:     uniquePackIDs(snapshot.PackIDs),
		status:      snapshot.Status,
		currentStep: strings.TrimSpace(snapshot.CurrentStep),
		startedBy:   strings.TrimSpace(snapshot.StartedBy),
		timeline:    append([]TimelineEvent(nil), snapshot.Timeline...),
		evidence:    append([]Evidence(nil), snapshot.Evidence...),
		hypotheses:  append([]Hypothesis(nil), snapshot.Hypotheses...),
		startedAt:   snapshot.StartedAt,
		updatedAt:   snapshot.UpdatedAt,
		completedAt: snapshot.CompletedAt,
		failure:     strings.TrimSpace(snapshot.Failure),
	}
	if err := investigation.Validate(); err != nil {
		return nil, err
	}
	return investigation, nil
}

type Snapshot struct {
	ID          ID
	IncidentID  incidentdomain.ID
	ServiceID   incidentdomain.ServiceID
	Environment incidentdomain.Environment
	PackIDs     []PackID
	Status      Status
	CurrentStep string
	StartedBy   string
	Timeline    []TimelineEvent
	Evidence    []Evidence
	Hypotheses  []Hypothesis
	StartedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	Failure     string
}

type TimelineEvent struct {
	ID        StepID
	Step      string
	Status    StepStatus
	Title     string
	Detail    string
	CreatedAt time.Time
}

func NewTimelineEvent(id StepID, step string, status StepStatus, title string, detail string, createdAt time.Time) (TimelineEvent, error) {
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	event := TimelineEvent{
		ID:        id,
		Step:      strings.TrimSpace(step),
		Status:    status,
		Title:     strings.TrimSpace(title),
		Detail:    strings.TrimSpace(detail),
		CreatedAt: createdAt,
	}
	if err := event.Validate(); err != nil {
		return TimelineEvent{}, err
	}
	return event, nil
}

func (e TimelineEvent) Validate() error {
	if strings.TrimSpace(string(e.ID)) == "" {
		return fmt.Errorf("%w: timeline event id is required", ErrInvalidInvestigation)
	}
	if e.Step == "" {
		return fmt.Errorf("%w: timeline step is required", ErrInvalidInvestigation)
	}
	if !e.Status.IsValid() {
		return fmt.Errorf("%w: timeline status %q", ErrInvalidInvestigation, e.Status)
	}
	if e.Title == "" {
		return fmt.Errorf("%w: timeline title is required", ErrInvalidInvestigation)
	}
	if e.CreatedAt.IsZero() {
		return fmt.Errorf("%w: timeline created time is required", ErrInvalidInvestigation)
	}
	return nil
}

func (i *Investigation) Start(step string, at time.Time) error {
	if !i.status.CanTransitionTo(StatusRunning) {
		return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, i.status, StatusRunning)
	}
	i.status = StatusRunning
	i.currentStep = strings.TrimSpace(step)
	if i.currentStep == "" {
		i.currentStep = "investigate"
	}
	i.touch(at)
	return nil
}

func (i *Investigation) AwaitApproval(at time.Time) error {
	return i.transitionTo(StatusAwaitingApproval, "awaiting_approval", at)
}

func (i *Investigation) AdvanceStep(step string, at time.Time) error {
	step = strings.TrimSpace(step)
	if step == "" {
		return fmt.Errorf("%w: current step is required", ErrInvalidInvestigation)
	}
	switch i.status {
	case StatusPending, StatusRunning, StatusAwaitingApproval:
		i.currentStep = step
		i.touch(at)
		return nil
	default:
		return fmt.Errorf("%w: cannot advance step while %s", ErrInvalidTransition, i.status)
	}
}

func (i *Investigation) Complete(at time.Time) error {
	if !i.status.CanTransitionTo(StatusCompleted) {
		return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, i.status, StatusCompleted)
	}
	i.status = StatusCompleted
	i.currentStep = "completed"
	i.failure = ""
	i.touch(at)
	completedAt := i.updatedAt
	i.completedAt = &completedAt
	return nil
}

func (i *Investigation) Fail(reason string, at time.Time) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return fmt.Errorf("%w: failure reason is required", ErrInvalidInvestigation)
	}
	if !i.status.CanTransitionTo(StatusFailed) {
		return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, i.status, StatusFailed)
	}
	i.status = StatusFailed
	i.currentStep = "failed"
	i.failure = reason
	i.touch(at)
	completedAt := i.updatedAt
	i.completedAt = &completedAt
	return nil
}

func (i *Investigation) AddTimelineEvent(event TimelineEvent) error {
	if err := event.Validate(); err != nil {
		return err
	}
	i.timeline = append(i.timeline, event)
	i.touch(event.CreatedAt)
	return nil
}

func (i *Investigation) AddEvidence(evidence Evidence) error {
	if err := evidence.Validate(); err != nil {
		return err
	}
	for _, existing := range i.evidence {
		if existing.ID() == evidence.ID() {
			return fmt.Errorf("%w: %s", ErrDuplicateEvidence, evidence.ID())
		}
	}
	i.evidence = append(i.evidence, evidence)
	i.touch(evidence.CollectedAt())
	return nil
}

func (i *Investigation) AddHypothesis(hypothesis Hypothesis) error {
	if err := hypothesis.Validate(); err != nil {
		return err
	}
	for _, existing := range i.hypotheses {
		if existing.ID() == hypothesis.ID() {
			return fmt.Errorf("%w: %s", ErrDuplicateHypothesis, hypothesis.ID())
		}
	}
	i.hypotheses = append(i.hypotheses, hypothesis)
	sort.SliceStable(i.hypotheses, func(left, right int) bool {
		return i.hypotheses[left].Confidence() > i.hypotheses[right].Confidence()
	})
	i.touch(time.Time{})
	return nil
}

func (i *Investigation) Validate() error {
	if strings.TrimSpace(string(i.id)) == "" {
		return fmt.Errorf("%w: investigation id is required", ErrInvalidInvestigation)
	}
	if strings.TrimSpace(string(i.incidentID)) == "" {
		return fmt.Errorf("%w: incident id is required", ErrInvalidInvestigation)
	}
	if strings.TrimSpace(string(i.serviceID)) == "" {
		return fmt.Errorf("%w: service id is required", ErrInvalidInvestigation)
	}
	if strings.TrimSpace(string(i.environment)) == "" {
		return fmt.Errorf("%w: environment is required", ErrInvalidInvestigation)
	}
	if len(i.packIDs) == 0 {
		return fmt.Errorf("%w: at least one pack is required", ErrInvalidInvestigation)
	}
	if !i.status.IsValid() {
		return fmt.Errorf("%w: status %q", ErrInvalidInvestigation, i.status)
	}
	if i.currentStep == "" {
		return fmt.Errorf("%w: current step is required", ErrInvalidInvestigation)
	}
	if i.startedBy == "" {
		return fmt.Errorf("%w: started by is required", ErrInvalidInvestigation)
	}
	if i.startedAt.IsZero() {
		return fmt.Errorf("%w: started at is required", ErrInvalidInvestigation)
	}
	if i.updatedAt.IsZero() {
		return fmt.Errorf("%w: updated at is required", ErrInvalidInvestigation)
	}
	if i.updatedAt.Before(i.startedAt) {
		return fmt.Errorf("%w: updated at cannot be before started at", ErrInvalidInvestigation)
	}
	for _, event := range i.timeline {
		if err := event.Validate(); err != nil {
			return err
		}
	}
	for _, evidence := range i.evidence {
		if err := evidence.Validate(); err != nil {
			return err
		}
	}
	for _, hypothesis := range i.hypotheses {
		if err := hypothesis.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (i *Investigation) Snapshot() Snapshot {
	return Snapshot{
		ID:          i.id,
		IncidentID:  i.incidentID,
		ServiceID:   i.serviceID,
		Environment: i.environment,
		PackIDs:     append([]PackID(nil), i.packIDs...),
		Status:      i.status,
		CurrentStep: i.currentStep,
		StartedBy:   i.startedBy,
		Timeline:    append([]TimelineEvent(nil), i.timeline...),
		Evidence:    append([]Evidence(nil), i.evidence...),
		Hypotheses:  append([]Hypothesis(nil), i.hypotheses...),
		StartedAt:   i.startedAt,
		UpdatedAt:   i.updatedAt,
		CompletedAt: i.completedAt,
		Failure:     i.failure,
	}
}

func (i *Investigation) transitionTo(next Status, step string, at time.Time) error {
	if !i.status.CanTransitionTo(next) {
		return fmt.Errorf("%w: %s to %s", ErrInvalidTransition, i.status, next)
	}
	i.status = next
	i.currentStep = step
	i.touch(at)
	return nil
}

func (i *Investigation) touch(at time.Time) {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	i.updatedAt = at
}

func (s Status) IsValid() bool {
	switch s {
	case StatusPending, StatusRunning, StatusAwaitingApproval, StatusCompleted, StatusFailed:
		return true
	default:
		return false
	}
}

func (s Status) CanTransitionTo(next Status) bool {
	if !s.IsValid() || !next.IsValid() {
		return false
	}
	if s == next {
		return true
	}
	switch s {
	case StatusPending:
		return next == StatusRunning || next == StatusFailed
	case StatusRunning:
		return next == StatusAwaitingApproval || next == StatusCompleted || next == StatusFailed
	case StatusAwaitingApproval:
		return next == StatusRunning || next == StatusCompleted || next == StatusFailed
	case StatusCompleted, StatusFailed:
		return false
	default:
		return false
	}
}

func (s StepStatus) IsValid() bool {
	switch s {
	case StepPending, StepRunning, StepComplete, StepFailed:
		return true
	default:
		return false
	}
}

func uniquePackIDs(items []PackID) []PackID {
	seen := map[PackID]struct{}{}
	result := make([]PackID, 0, len(items))
	for _, item := range items {
		item = PackID(strings.TrimSpace(string(item)))
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

func (i *Investigation) ID() ID {
	return i.id
}

func (i *Investigation) IncidentID() incidentdomain.ID {
	return i.incidentID
}

func (i *Investigation) ServiceID() incidentdomain.ServiceID {
	return i.serviceID
}

func (i *Investigation) Environment() incidentdomain.Environment {
	return i.environment
}

func (i *Investigation) PackIDs() []PackID {
	return append([]PackID(nil), i.packIDs...)
}

func (i *Investigation) Status() Status {
	return i.status
}

func (i *Investigation) CurrentStep() string {
	return i.currentStep
}

func (i *Investigation) StartedBy() string {
	return i.startedBy
}

func (i *Investigation) Timeline() []TimelineEvent {
	return append([]TimelineEvent(nil), i.timeline...)
}

func (i *Investigation) Evidence() []Evidence {
	return append([]Evidence(nil), i.evidence...)
}

func (i *Investigation) Hypotheses() []Hypothesis {
	return append([]Hypothesis(nil), i.hypotheses...)
}

func (i *Investigation) StartedAt() time.Time {
	return i.startedAt
}

func (i *Investigation) UpdatedAt() time.Time {
	return i.updatedAt
}

func (i *Investigation) CompletedAt() *time.Time {
	return i.completedAt
}

func (i *Investigation) Failure() string {
	return i.failure
}
