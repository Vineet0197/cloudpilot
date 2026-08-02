/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package service

import (
	"errors"
	"fmt"

	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

var ErrInvalidProfile = errors.New("invalid service profile")

type ID string
type Environment string

type Profile struct {
	id          ID
	name        string
	environment Environment
	namespace   string
	selectors   map[string]string
	packIDs     []string
	signals     map[string]string
	metadata    map[string]string
}

type NewProfileParams struct {
	ID          ID
	Name        string
	Environment Environment
	Namespace   string
	Selectors   map[string]string
	PackIDs     []string
	Signals     map[string]string
	Metadata    map[string]string
}

func NewProfile(params NewProfileParams) (*Profile, error) {
	profile := &Profile{
		id:          ID(validation.CleanString(string(params.ID))),
		name:        validation.CleanString(params.Name),
		environment: Environment(validation.CleanString(string(params.Environment))),
		namespace:   validation.CleanString(params.Namespace),
		selectors:   validation.CleanMap(params.Selectors),
		packIDs:     validation.UniqueStrings(params.PackIDs),
		signals:     validation.CleanMap(params.Signals),
		metadata:    validation.CleanMap(params.Metadata),
	}
	if err := profile.Validate(); err != nil {
		return nil, err
	}
	return profile, nil
}

func Rehydrate(snapshot Snapshot) (*Profile, error) {
	return NewProfile(NewProfileParams{
		ID:          snapshot.ID,
		Name:        snapshot.Name,
		Environment: snapshot.Environment,
		Namespace:   snapshot.Namespace,
		Selectors:   snapshot.Selectors,
		PackIDs:     snapshot.PackIDs,
		Signals:     snapshot.Signals,
		Metadata:    snapshot.Metadata,
	})
}

type Snapshot struct {
	ID          ID
	Name        string
	Environment Environment
	Namespace   string
	Selectors   map[string]string
	PackIDs     []string
	Signals     map[string]string
	Metadata    map[string]string
}

func (p *Profile) Validate() error {
	if validation.IsBlank(string(p.id)) {
		return fmt.Errorf("%w: id is required", ErrInvalidProfile)
	}
	if p.name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidProfile)
	}
	if validation.IsBlank(string(p.environment)) {
		return fmt.Errorf("%w: environment is required", ErrInvalidProfile)
	}
	if p.namespace == "" {
		return fmt.Errorf("%w: namespace is required", ErrInvalidProfile)
	}
	if len(p.selectors) == 0 {
		return fmt.Errorf("%w: at least one selector is required", ErrInvalidProfile)
	}
	if len(p.packIDs) == 0 {
		return fmt.Errorf("%w: at least one pack is required", ErrInvalidProfile)
	}
	return nil
}

func (p *Profile) UsesPack(packID string) bool {
	packID = validation.CleanString(packID)
	for _, existing := range p.packIDs {
		if existing == packID {
			return true
		}
	}
	return false
}

func (p *Profile) Signal(name string) (string, bool) {
	value, ok := p.signals[validation.CleanString(name)]
	return value, ok
}

func (p *Profile) Snapshot() Snapshot {
	return Snapshot{
		ID:          p.id,
		Name:        p.name,
		Environment: p.environment,
		Namespace:   p.namespace,
		Selectors:   cloneMap(p.selectors),
		PackIDs:     append([]string(nil), p.packIDs...),
		Signals:     cloneMap(p.signals),
		Metadata:    cloneMap(p.metadata),
	}
}

func (p *Profile) ID() ID                       { return p.id }
func (p *Profile) Name() string                 { return p.name }
func (p *Profile) Environment() Environment     { return p.environment }
func (p *Profile) Namespace() string            { return p.namespace }
func (p *Profile) Selectors() map[string]string { return cloneMap(p.selectors) }
func (p *Profile) PackIDs() []string            { return append([]string(nil), p.packIDs...) }
func (p *Profile) Signals() map[string]string   { return cloneMap(p.signals) }
func (p *Profile) Metadata() map[string]string  { return cloneMap(p.metadata) }

func cloneMap(source map[string]string) map[string]string {
	return validation.CloneMap(source)
}
