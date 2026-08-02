/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package memory

import (
	"context"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type IncidentRepository struct {
	store *Store
}

var _ outbound.IncidentRepository = (*IncidentRepository)(nil)

func (r *IncidentRepository) Save(_ context.Context, item *incidentdomain.Incident) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.incidents[item.ID()] = item.Snapshot()
	return nil
}

func (r *IncidentRepository) FindByID(_ context.Context, id incidentdomain.ID) (*incidentdomain.Incident, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	snapshot, ok := r.store.incidents[id]
	if !ok {
		return nil, ErrNotFound
	}
	return incidentdomain.Rehydrate(snapshot)
}

func (r *IncidentRepository) List(_ context.Context, filter outbound.IncidentFilter) ([]*incidentdomain.Incident, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	items := make([]*incidentdomain.Incident, 0, len(r.store.incidents))
	for _, snapshot := range r.store.incidents {
		if filter.ServiceID != "" && snapshot.ServiceID != filter.ServiceID {
			continue
		}
		if filter.Environment != "" && snapshot.Environment != filter.Environment {
			continue
		}
		if filter.Severity != "" && snapshot.Severity != filter.Severity {
			continue
		}
		if filter.Status != "" && snapshot.Status != filter.Status {
			continue
		}
		item, err := incidentdomain.Rehydrate(snapshot)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return paginate(items, filter.Limit, filter.Offset), nil
}

func (r *IncidentRepository) Update(_ context.Context, item *incidentdomain.Incident) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.incidents[item.ID()]; !ok {
		return ErrNotFound
	}
	r.store.incidents[item.ID()] = item.Snapshot()
	return nil
}
