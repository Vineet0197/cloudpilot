/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package registry

import (
	"context"

	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type PolicyRepository struct {
	defaultID policydomain.ID
	items     map[policydomain.ID]*policydomain.Set
}

type policySetYAML struct {
	ID    policydomain.ID  `yaml:"id"`
	Name  string           `yaml:"name"`
	Rules []policyRuleYAML `yaml:"rules"`
}

type policyRuleYAML struct {
	ID              policydomain.ID            `yaml:"id"`
	Name            string                     `yaml:"name"`
	Environments    []policydomain.Environment `yaml:"environments"`
	ServiceIDs      []servicedomain.ID         `yaml:"service_ids"`
	ActionTypes     []remediation.ActionType   `yaml:"action_types"`
	MaxAutoRisk     remediation.Risk           `yaml:"max_auto_risk"`
	BlockedRisks    []remediation.Risk         `yaml:"blocked_risks"`
	RequireApproval bool                       `yaml:"require_approval"`
	Reason          string                     `yaml:"reason"`
}

var _ outbound.PolicyRepository = (*PolicyRepository)(nil)

func NewPolicyRepository(defaultID policydomain.ID, sets ...*policydomain.Set) *PolicyRepository {
	items := map[policydomain.ID]*policydomain.Set{}
	for _, set := range sets {
		if set == nil {
			continue
		}
		items[set.ID()] = set
		if defaultID == "" {
			defaultID = set.ID()
		}
	}
	return &PolicyRepository{defaultID: defaultID, items: items}
}

func LoadPolicyRepository(paths ...string) (*PolicyRepository, error) {
	files, err := yamlFiles(paths...)
	if err != nil {
		return nil, err
	}
	sets := make([]*policydomain.Set, 0, len(files))
	for _, file := range files {
		var payload policySetYAML
		if err := readYAMLFile(file, &payload); err != nil {
			return nil, err
		}
		rules := make([]policydomain.Rule, 0, len(payload.Rules))
		for _, item := range payload.Rules {
			rule, err := policydomain.NewRule(policydomain.NewRuleParams{
				ID:              item.ID,
				Name:            item.Name,
				Environments:    item.Environments,
				ServiceIDs:      item.ServiceIDs,
				ActionTypes:     item.ActionTypes,
				MaxAutoRisk:     item.MaxAutoRisk,
				BlockedRisks:    item.BlockedRisks,
				RequireApproval: item.RequireApproval,
				Reason:          item.Reason,
			})
			if err != nil {
				return nil, err
			}
			rules = append(rules, rule)
		}
		set, err := policydomain.NewSet(policydomain.NewSetParams{
			ID:    payload.ID,
			Name:  payload.Name,
			Rules: rules,
		})
		if err != nil {
			return nil, err
		}
		sets = append(sets, set)
	}
	return NewPolicyRepository("", sets...), nil
}

func (r *PolicyRepository) Save(_ context.Context, policySet *policydomain.Set) error {
	r.items[policySet.ID()] = policySet
	if r.defaultID == "" {
		r.defaultID = policySet.ID()
	}
	return nil
}

func (r *PolicyRepository) FindByID(_ context.Context, id policydomain.ID) (*policydomain.Set, error) {
	set, ok := r.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return set, nil
}

func (r *PolicyRepository) Default(ctx context.Context) (*policydomain.Set, error) {
	if r.defaultID == "" {
		return nil, ErrNotFound
	}
	return r.FindByID(ctx, r.defaultID)
}

func (r *PolicyRepository) List(_ context.Context, filter outbound.PolicyFilter) ([]*policydomain.Set, error) {
	items := []*policydomain.Set{}
	for _, set := range r.items {
		if filter.Environment != "" && !policySetAppliesToEnvironment(set, filter.Environment) {
			continue
		}
		items = append(items, set)
	}
	return paginate(items, filter.Limit, filter.Offset), nil
}

func policySetAppliesToEnvironment(set *policydomain.Set, environment policydomain.Environment) bool {
	for _, rule := range set.Rules() {
		if len(rule.Environments()) == 0 {
			return true
		}
		for _, item := range rule.Environments() {
			if item == environment {
				return true
			}
		}
	}
	return false
}
