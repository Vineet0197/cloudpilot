/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package pack

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidPack = errors.New("invalid pack")

type ID string
type Capability string
type Step string

type Pack struct {
	id            ID
	name          string
	version       string
	description   string
	symptoms      []string
	requiredTools []string
	capabilities  []Capability
	workflow      []Step
	publicSafe    bool
}

type NewPackParams struct {
	ID            ID
	Name          string
	Version       string
	Description   string
	Symptoms      []string
	RequiredTools []string
	Capabilities  []Capability
	Workflow      []Step
	PublicSafe    bool
}

func New(params NewPackParams) (*Pack, error) {
	pack := &Pack{
		id:            ID(strings.TrimSpace(string(params.ID))),
		name:          strings.TrimSpace(params.Name),
		version:       strings.TrimSpace(params.Version),
		description:   strings.TrimSpace(params.Description),
		symptoms:      uniqueStrings(params.Symptoms),
		requiredTools: uniqueStrings(params.RequiredTools),
		capabilities:  uniqueCapabilities(params.Capabilities),
		workflow:      uniqueSteps(params.Workflow),
		publicSafe:    params.PublicSafe,
	}
	if err := pack.Validate(); err != nil {
		return nil, err
	}
	return pack, nil
}

func Rehydrate(snapshot Snapshot) (*Pack, error) {
	return New(NewPackParams{
		ID:            snapshot.ID,
		Name:          snapshot.Name,
		Version:       snapshot.Version,
		Description:   snapshot.Description,
		Symptoms:      snapshot.Symptoms,
		RequiredTools: snapshot.RequiredTools,
		Capabilities:  snapshot.Capabilities,
		Workflow:      snapshot.Workflow,
		PublicSafe:    snapshot.PublicSafe,
	})
}

type Snapshot struct {
	ID            ID
	Name          string
	Version       string
	Description   string
	Symptoms      []string
	RequiredTools []string
	Capabilities  []Capability
	Workflow      []Step
	PublicSafe    bool
}

func (p *Pack) Validate() error {
	if strings.TrimSpace(string(p.id)) == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidPack)
	}
	if p.name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidPack)
	}
	if p.version == "" {
		return fmt.Errorf("%w: version is required", ErrInvalidPack)
	}
	if len(p.symptoms) == 0 {
		return fmt.Errorf("%w: at least one symptom is required", ErrInvalidPack)
	}
	if len(p.capabilities) == 0 {
		return fmt.Errorf("%w: at least one capability is required", ErrInvalidPack)
	}
	if len(p.workflow) == 0 {
		return fmt.Errorf("%w: at least one workflow step is required", ErrInvalidPack)
	}
	return nil
}

func (p *Pack) SupportsSymptom(symptom string) bool {
	symptom = strings.TrimSpace(symptom)
	for _, existing := range p.symptoms {
		if existing == symptom {
			return true
		}
	}
	return false
}

func (p *Pack) HasCapability(capability Capability) bool {
	capability = Capability(strings.TrimSpace(string(capability)))
	for _, existing := range p.capabilities {
		if existing == capability {
			return true
		}
	}
	return false
}

func (p *Pack) Snapshot() Snapshot {
	return Snapshot{
		ID:            p.id,
		Name:          p.name,
		Version:       p.version,
		Description:   p.description,
		Symptoms:      append([]string(nil), p.symptoms...),
		RequiredTools: append([]string(nil), p.requiredTools...),
		Capabilities:  append([]Capability(nil), p.capabilities...),
		Workflow:      append([]Step(nil), p.workflow...),
		PublicSafe:    p.publicSafe,
	}
}

func (p *Pack) ID() ID                     { return p.id }
func (p *Pack) Name() string               { return p.name }
func (p *Pack) Version() string            { return p.version }
func (p *Pack) Description() string        { return p.description }
func (p *Pack) Symptoms() []string         { return append([]string(nil), p.symptoms...) }
func (p *Pack) RequiredTools() []string    { return append([]string(nil), p.requiredTools...) }
func (p *Pack) Capabilities() []Capability { return append([]Capability(nil), p.capabilities...) }
func (p *Pack) Workflow() []Step           { return append([]Step(nil), p.workflow...) }
func (p *Pack) PublicSafe() bool           { return p.publicSafe }

func uniqueStrings(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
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

func uniqueCapabilities(values []Capability) []Capability {
	seen := map[Capability]struct{}{}
	result := make([]Capability, 0, len(values))
	for _, value := range values {
		value = Capability(strings.TrimSpace(string(value)))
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

func uniqueSteps(values []Step) []Step {
	seen := map[Step]struct{}{}
	result := make([]Step, 0, len(values))
	for _, value := range values {
		value = Step(strings.TrimSpace(string(value)))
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
