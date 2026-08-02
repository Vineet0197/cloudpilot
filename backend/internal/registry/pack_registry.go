/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package registry

import (
	"context"

	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type PackRegistry struct {
	items map[packdomain.ID]*packdomain.Pack
}

type packYAML struct {
	ID            packdomain.ID           `yaml:"id"`
	Name          string                  `yaml:"name"`
	Version       string                  `yaml:"version"`
	Description   string                  `yaml:"description"`
	Symptoms      []string                `yaml:"symptoms"`
	RequiredTools []string                `yaml:"required_tools"`
	Capabilities  []packdomain.Capability `yaml:"capabilities"`
	Workflow      []packdomain.Step       `yaml:"workflow"`
	PublicSafe    bool                    `yaml:"public_safe"`
}

var _ outbound.PackRegistry = (*PackRegistry)(nil)

func NewPackRegistry(packs ...*packdomain.Pack) *PackRegistry {
	items := map[packdomain.ID]*packdomain.Pack{}
	for _, pack := range packs {
		if pack != nil {
			items[pack.ID()] = pack
		}
	}
	return &PackRegistry{items: items}
}

func LoadPackRegistry(paths ...string) (*PackRegistry, error) {
	files, err := yamlFiles(paths...)
	if err != nil {
		return nil, err
	}
	packs := make([]*packdomain.Pack, 0, len(files))
	for _, file := range files {
		var payload packYAML
		if err := readYAMLFile(file, &payload); err != nil {
			return nil, err
		}
		pack, err := packdomain.New(packdomain.NewPackParams{
			ID:            payload.ID,
			Name:          payload.Name,
			Version:       payload.Version,
			Description:   payload.Description,
			Symptoms:      payload.Symptoms,
			RequiredTools: payload.RequiredTools,
			Capabilities:  payload.Capabilities,
			Workflow:      payload.Workflow,
			PublicSafe:    payload.PublicSafe,
		})
		if err != nil {
			return nil, err
		}
		packs = append(packs, pack)
	}
	return NewPackRegistry(packs...), nil
}

func (r *PackRegistry) FindByID(_ context.Context, id packdomain.ID) (*packdomain.Pack, error) {
	pack, ok := r.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return packdomain.Rehydrate(pack.Snapshot())
}

func (r *PackRegistry) List(_ context.Context, filter outbound.PackFilter) ([]*packdomain.Pack, error) {
	items := []*packdomain.Pack{}
	for _, pack := range r.items {
		if filter.PublicSafe && !pack.PublicSafe() {
			continue
		}
		if filter.Capability != "" && !pack.HasCapability(filter.Capability) {
			continue
		}
		if filter.Symptom != "" && !pack.SupportsSymptom(filter.Symptom) {
			continue
		}
		if filter.RequiredTool != "" && !containsString(pack.RequiredTools(), filter.RequiredTool) {
			continue
		}
		copy, err := packdomain.Rehydrate(pack.Snapshot())
		if err != nil {
			return nil, err
		}
		items = append(items, copy)
	}
	return paginate(items, filter.Limit, filter.Offset), nil
}

func (r *PackRegistry) FindByCapability(ctx context.Context, capability packdomain.Capability) ([]*packdomain.Pack, error) {
	return r.List(ctx, outbound.PackFilter{Capability: capability})
}

func (r *PackRegistry) FindBySymptom(ctx context.Context, symptom string) ([]*packdomain.Pack, error) {
	return r.List(ctx, outbound.PackFilter{Symptom: symptom})
}
