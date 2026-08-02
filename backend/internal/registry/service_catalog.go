/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package registry

import (
	"context"
	"sync"

	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type ServiceCatalog struct {
	mu    sync.RWMutex
	items map[servicedomain.ID]*servicedomain.Profile
}

type serviceProfileYAML struct {
	ID          servicedomain.ID          `yaml:"id"`
	Name        string                    `yaml:"name"`
	Environment servicedomain.Environment `yaml:"environment"`
	Namespace   string                    `yaml:"namespace"`
	Selectors   map[string]string         `yaml:"selectors"`
	PackIDs     []string                  `yaml:"pack_ids"`
	Packs       []string                  `yaml:"packs"`
	Signals     map[string]string         `yaml:"signals"`
	Metadata    map[string]string         `yaml:"metadata"`
}

var _ outbound.ServiceCatalog = (*ServiceCatalog)(nil)

func NewServiceCatalog(profiles ...*servicedomain.Profile) *ServiceCatalog {
	items := map[servicedomain.ID]*servicedomain.Profile{}
	for _, profile := range profiles {
		if profile != nil {
			items[profile.ID()] = profile
		}
	}
	return &ServiceCatalog{items: items}
}

func LoadServiceCatalog(paths ...string) (*ServiceCatalog, error) {
	files, err := yamlFiles(paths...)
	if err != nil {
		return nil, err
	}
	profiles := make([]*servicedomain.Profile, 0, len(files))
	for _, file := range files {
		var payload serviceProfileYAML
		if err := readYAMLFile(file, &payload); err != nil {
			return nil, err
		}
		packIDs := payload.PackIDs
		if len(packIDs) == 0 {
			packIDs = payload.Packs
		}
		profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
			ID:          payload.ID,
			Name:        payload.Name,
			Environment: payload.Environment,
			Namespace:   payload.Namespace,
			Selectors:   payload.Selectors,
			PackIDs:     packIDs,
			Signals:     payload.Signals,
			Metadata:    payload.Metadata,
		})
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return NewServiceCatalog(profiles...), nil
}

func (c *ServiceCatalog) FindByID(_ context.Context, id servicedomain.ID) (*servicedomain.Profile, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	profile, ok := c.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return servicedomain.Rehydrate(profile.Snapshot())
}

func (c *ServiceCatalog) List(_ context.Context, filter outbound.ServiceFilter) ([]*servicedomain.Profile, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	items := []*servicedomain.Profile{}
	for _, profile := range c.items {
		if filter.Environment != "" && profile.Environment() != filter.Environment {
			continue
		}
		if filter.Namespace != "" && profile.Namespace() != filter.Namespace {
			continue
		}
		if filter.PackID != "" && !profile.UsesPack(filter.PackID) {
			continue
		}
		if len(filter.Selector) > 0 && !matchesSelectors(profile.Selectors(), filter.Selector) {
			continue
		}
		copy, err := servicedomain.Rehydrate(profile.Snapshot())
		if err != nil {
			return nil, err
		}
		items = append(items, copy)
	}
	return paginate(items, filter.Limit, filter.Offset), nil
}

func (c *ServiceCatalog) Save(_ context.Context, profile *servicedomain.Profile) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.items[profile.ID()]; exists {
		return ErrAlreadyExists
	}
	copy, err := servicedomain.Rehydrate(profile.Snapshot())
	if err != nil {
		return err
	}
	c.items[copy.ID()] = copy
	return nil
}

func matchesSelectors(source map[string]string, filter map[string]string) bool {
	for key, value := range filter {
		if source[key] != value {
			return false
		}
	}
	return true
}
