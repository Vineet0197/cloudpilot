/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package policy

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

var ErrInvalidPolicy = errors.New("invalid policy")

type ID string
type Environment string
type Decision string

const (
	DecisionAllow           Decision = "allow"
	DecisionRequireApproval Decision = "require_approval"
	DecisionDeny            Decision = "deny"
)

type Rule struct {
	id              ID
	name            string
	environments    []Environment
	serviceIDs      []servicedomain.ID
	actionTypes     []remediation.ActionType
	maxAutoRisk     remediation.Risk
	blockedRisks    []remediation.Risk
	requireApproval bool
	reason          string
}

type NewRuleParams struct {
	ID              ID
	Name            string
	Environments    []Environment
	ServiceIDs      []servicedomain.ID
	ActionTypes     []remediation.ActionType
	MaxAutoRisk     remediation.Risk
	BlockedRisks    []remediation.Risk
	RequireApproval bool
	Reason          string
}

func NewRule(params NewRuleParams) (Rule, error) {
	rule := Rule{
		id:              ID(strings.TrimSpace(string(params.ID))),
		name:            strings.TrimSpace(params.Name),
		environments:    uniqueEnvironments(params.Environments),
		serviceIDs:      uniqueServiceIDs(params.ServiceIDs),
		actionTypes:     uniqueActionTypes(params.ActionTypes),
		maxAutoRisk:     params.MaxAutoRisk,
		blockedRisks:    uniqueRisks(params.BlockedRisks),
		requireApproval: params.RequireApproval,
		reason:          strings.TrimSpace(params.Reason),
	}
	if err := rule.Validate(); err != nil {
		return Rule{}, err
	}
	return rule, nil
}

func (r Rule) Validate() error {
	if strings.TrimSpace(string(r.id)) == "" {
		return fmt.Errorf("%w: rule id is required", ErrInvalidPolicy)
	}
	if r.name == "" {
		return fmt.Errorf("%w: rule name is required", ErrInvalidPolicy)
	}
	if r.reason == "" {
		return fmt.Errorf("%w: rule reason is required", ErrInvalidPolicy)
	}
	if r.maxAutoRisk != "" && !r.maxAutoRisk.IsValid() {
		return fmt.Errorf("%w: max auto risk %q", ErrInvalidPolicy, r.maxAutoRisk)
	}
	for _, risk := range r.blockedRisks {
		if !risk.IsValid() {
			return fmt.Errorf("%w: blocked risk %q", ErrInvalidPolicy, risk)
		}
	}
	for _, actionType := range r.actionTypes {
		if !actionType.IsValid() {
			return fmt.Errorf("%w: action type %q", ErrInvalidPolicy, actionType)
		}
	}
	return nil
}

func (r Rule) AppliesTo(service *servicedomain.Profile, action remediation.Action, plan *remediation.Plan) bool {
	if service == nil || plan == nil {
		return false
	}
	if len(r.environments) > 0 && !containsEnvironment(r.environments, Environment(service.Environment())) {
		return false
	}
	if len(r.serviceIDs) > 0 && !containsServiceID(r.serviceIDs, service.ID()) {
		return false
	}
	if len(r.actionTypes) > 0 && !containsActionType(r.actionTypes, action.Type()) {
		return false
	}
	return true
}

func (r Rule) Evaluate(service *servicedomain.Profile, action remediation.Action, plan *remediation.Plan) Evaluation {
	if !r.AppliesTo(service, action, plan) {
		return Evaluation{Decision: DecisionAllow, RuleID: r.id, Reason: "rule does not apply"}
	}
	if containsRisk(r.blockedRisks, plan.Risk()) {
		return Evaluation{Decision: DecisionDeny, RuleID: r.id, Reason: r.reason}
	}
	if r.requireApproval || plan.RequiresApproval() {
		return Evaluation{Decision: DecisionRequireApproval, RuleID: r.id, Reason: r.reason}
	}
	if r.maxAutoRisk != "" && riskRank(plan.Risk()) < riskRank(r.maxAutoRisk) {
		return Evaluation{Decision: DecisionRequireApproval, RuleID: r.id, Reason: r.reason}
	}
	return Evaluation{Decision: DecisionAllow, RuleID: r.id, Reason: r.reason}
}

type Set struct {
	id    ID
	name  string
	rules []Rule
}

type NewSetParams struct {
	ID    ID
	Name  string
	Rules []Rule
}

func NewSet(params NewSetParams) (*Set, error) {
	set := &Set{
		id:    ID(strings.TrimSpace(string(params.ID))),
		name:  strings.TrimSpace(params.Name),
		rules: append([]Rule(nil), params.Rules...),
	}
	if err := set.Validate(); err != nil {
		return nil, err
	}
	return set, nil
}

func (s *Set) Validate() error {
	if strings.TrimSpace(string(s.id)) == "" {
		return fmt.Errorf("%w: policy set id is required", ErrInvalidPolicy)
	}
	if s.name == "" {
		return fmt.Errorf("%w: policy set name is required", ErrInvalidPolicy)
	}
	seen := map[ID]struct{}{}
	for _, rule := range s.rules {
		if err := rule.Validate(); err != nil {
			return err
		}
		if _, ok := seen[rule.ID()]; ok {
			return fmt.Errorf("%w: duplicate rule %s", ErrInvalidPolicy, rule.ID())
		}
		seen[rule.ID()] = struct{}{}
	}
	return nil
}

func (s *Set) Evaluate(service *servicedomain.Profile, action remediation.Action, plan *remediation.Plan) Evaluation {
	final := Evaluation{Decision: DecisionAllow, Reason: "no policy rule denied or required approval"}
	for _, rule := range s.rules {
		evaluation := rule.Evaluate(service, action, plan)
		if evaluation.Decision == DecisionDeny {
			return evaluation
		}
		if evaluation.Decision == DecisionRequireApproval {
			final = evaluation
		}
	}
	return final
}

type Evaluation struct {
	Decision Decision
	RuleID   ID
	Reason   string
}

func (d Decision) IsValid() bool {
	switch d {
	case DecisionAllow, DecisionRequireApproval, DecisionDeny:
		return true
	default:
		return false
	}
}

func (r Rule) ID() ID                      { return r.id }
func (r Rule) Name() string                { return r.name }
func (r Rule) Environments() []Environment { return append([]Environment(nil), r.environments...) }
func (r Rule) ServiceIDs() []servicedomain.ID {
	return append([]servicedomain.ID(nil), r.serviceIDs...)
}
func (r Rule) ActionTypes() []remediation.ActionType {
	return append([]remediation.ActionType(nil), r.actionTypes...)
}
func (r Rule) MaxAutoRisk() remediation.Risk { return r.maxAutoRisk }
func (r Rule) BlockedRisks() []remediation.Risk {
	return append([]remediation.Risk(nil), r.blockedRisks...)
}
func (r Rule) RequireApproval() bool { return r.requireApproval }
func (r Rule) Reason() string        { return r.reason }

func (s *Set) ID() ID        { return s.id }
func (s *Set) Name() string  { return s.name }
func (s *Set) Rules() []Rule { return append([]Rule(nil), s.rules...) }

func riskRank(risk remediation.Risk) int {
	switch risk {
	case remediation.RiskLow:
		return 1
	case remediation.RiskMedium:
		return 2
	case remediation.RiskHigh:
		return 3
	default:
		return 999
	}
}

func uniqueEnvironments(values []Environment) []Environment {
	seen := map[Environment]struct{}{}
	result := make([]Environment, 0, len(values))
	for _, value := range values {
		value = Environment(strings.TrimSpace(string(value)))
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func uniqueServiceIDs(values []servicedomain.ID) []servicedomain.ID {
	seen := map[servicedomain.ID]struct{}{}
	result := make([]servicedomain.ID, 0, len(values))
	for _, value := range values {
		value = servicedomain.ID(strings.TrimSpace(string(value)))
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func uniqueActionTypes(values []remediation.ActionType) []remediation.ActionType {
	seen := map[remediation.ActionType]struct{}{}
	result := make([]remediation.ActionType, 0, len(values))
	for _, value := range values {
		value = remediation.ActionType(strings.TrimSpace(string(value)))
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func uniqueRisks(values []remediation.Risk) []remediation.Risk {
	seen := map[remediation.Risk]struct{}{}
	result := make([]remediation.Risk, 0, len(values))
	for _, value := range values {
		value = remediation.Risk(strings.TrimSpace(string(value)))
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func containsEnvironment(values []Environment, candidate Environment) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func containsServiceID(values []servicedomain.ID, candidate servicedomain.ID) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func containsActionType(values []remediation.ActionType, candidate remediation.ActionType) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func containsRisk(values []remediation.Risk, candidate remediation.Risk) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}
