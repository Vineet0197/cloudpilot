/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package remediation

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidRemediation      = errors.New("invalid remediation")
	ErrInvalidActionTransition = errors.New("invalid action transition")
	ErrDuplicateAction         = errors.New("duplicate remediation action")
	ErrActionNotFound          = errors.New("remediation action not found")
)

type ID string
type Risk string

const (
	RiskLow    Risk = "low"
	RiskMedium Risk = "medium"
	RiskHigh   Risk = "high"
)

type Plan struct {
	id               ID
	title            string
	risk             Risk
	blastRadius      string
	steps            []string
	rollback         string
	requiresApproval bool
	actions          []Action
}

type NewPlanParams struct {
	ID               ID
	Title            string
	Risk             Risk
	BlastRadius      string
	Steps            []string
	Rollback         string
	RequiresApproval bool
	Actions          []Action
}

func NewPlan(params NewPlanParams) (*Plan, error) {
	plan := &Plan{
		id:               params.ID,
		title:            strings.TrimSpace(params.Title),
		risk:             params.Risk,
		blastRadius:      strings.TrimSpace(params.BlastRadius),
		steps:            cleanStrings(params.Steps),
		rollback:         strings.TrimSpace(params.Rollback),
		requiresApproval: params.RequiresApproval,
		actions:          append([]Action(nil), params.Actions...),
	}
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	return plan, nil
}

func (p *Plan) Validate() error {
	if strings.TrimSpace(string(p.id)) == "" {
		return fmt.Errorf("%w: remediation id is required", ErrInvalidRemediation)
	}
	if p.title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidRemediation)
	}
	if !p.risk.IsValid() {
		return fmt.Errorf("%w: risk %q", ErrInvalidRemediation, p.risk)
	}
	if p.blastRadius == "" {
		return fmt.Errorf("%w: blast radius is required", ErrInvalidRemediation)
	}
	if len(p.steps) == 0 {
		return fmt.Errorf("%w: at least one step is required", ErrInvalidRemediation)
	}
	if p.rollback == "" {
		return fmt.Errorf("%w: rollback is required", ErrInvalidRemediation)
	}
	seen := map[ActionID]struct{}{}
	for _, action := range p.actions {
		if err := action.Validate(); err != nil {
			return err
		}
		if action.RemediationID() != p.id {
			return fmt.Errorf("%w: action %s belongs to remediation %s", ErrInvalidRemediation, action.ID(), action.RemediationID())
		}
		if _, ok := seen[action.ID()]; ok {
			return fmt.Errorf("%w: %s", ErrDuplicateAction, action.ID())
		}
		seen[action.ID()] = struct{}{}
	}
	return nil
}

func (p *Plan) AddAction(action Action) error {
	if action.RemediationID() != p.id {
		return fmt.Errorf("%w: action %s belongs to remediation %s", ErrInvalidRemediation, action.ID(), action.RemediationID())
	}
	if err := action.Validate(); err != nil {
		return err
	}
	for _, existing := range p.actions {
		if existing.ID() == action.ID() {
			return fmt.Errorf("%w: %s", ErrDuplicateAction, action.ID())
		}
	}
	p.actions = append(p.actions, action)
	return nil
}

func (p *Plan) Action(id ActionID) (Action, bool) {
	for _, action := range p.actions {
		if action.ID() == id {
			return action, true
		}
	}
	return Action{}, false
}

func (p *Plan) ReplaceAction(action Action) error {
	if action.RemediationID() != p.id {
		return fmt.Errorf("%w: action %s belongs to remediation %s", ErrInvalidRemediation, action.ID(), action.RemediationID())
	}
	if err := action.Validate(); err != nil {
		return err
	}
	for index, existing := range p.actions {
		if existing.ID() == action.ID() {
			p.actions[index] = action
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrActionNotFound, action.ID())
}

func (r Risk) IsValid() bool {
	switch r {
	case RiskLow, RiskMedium, RiskHigh:
		return true
	default:
		return false
	}
}

func (p *Plan) ID() ID                 { return p.id }
func (p *Plan) Title() string          { return p.title }
func (p *Plan) Risk() Risk             { return p.risk }
func (p *Plan) BlastRadius() string    { return p.blastRadius }
func (p *Plan) Steps() []string        { return append([]string(nil), p.steps...) }
func (p *Plan) Rollback() string       { return p.rollback }
func (p *Plan) RequiresApproval() bool { return p.requiresApproval }
func (p *Plan) Actions() []Action      { return append([]Action(nil), p.actions...) }

type Snapshot struct {
	ID               ID
	Title            string
	Risk             Risk
	BlastRadius      string
	Steps            []string
	Rollback         string
	RequiresApproval bool
	Actions          []Action
}

func (p *Plan) Snapshot() Snapshot {
	return Snapshot{
		ID:               p.id,
		Title:            p.title,
		Risk:             p.risk,
		BlastRadius:      p.blastRadius,
		Steps:            append([]string(nil), p.steps...),
		Rollback:         p.rollback,
		RequiresApproval: p.requiresApproval,
		Actions:          append([]Action(nil), p.actions...),
	}
}

func Rehydrate(snapshot Snapshot) (*Plan, error) {
	return NewPlan(NewPlanParams{
		ID:               snapshot.ID,
		Title:            snapshot.Title,
		Risk:             snapshot.Risk,
		BlastRadius:      snapshot.BlastRadius,
		Steps:            snapshot.Steps,
		Rollback:         snapshot.Rollback,
		RequiresApproval: snapshot.RequiresApproval,
		Actions:          snapshot.Actions,
	})
}

func cleanStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
