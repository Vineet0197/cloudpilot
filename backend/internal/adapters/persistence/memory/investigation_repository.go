/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package memory

import (
	"context"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type InvestigationRepository struct {
	store *Store
}

var _ outbound.InvestigationRepository = (*InvestigationRepository)(nil)

func (r *InvestigationRepository) Save(_ context.Context, item *investigationdomain.Investigation) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.investigations[item.ID()] = item.Snapshot()
	return nil
}

func (r *InvestigationRepository) FindByID(_ context.Context, id investigationdomain.ID) (*investigationdomain.Investigation, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	snapshot, ok := r.store.investigations[id]
	if !ok {
		return nil, ErrNotFound
	}
	return investigationdomain.Rehydrate(snapshot)
}

func (r *InvestigationRepository) FindByIncidentID(_ context.Context, id incidentdomain.ID) (*investigationdomain.Investigation, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	for _, snapshot := range r.store.investigations {
		if snapshot.IncidentID == id {
			return investigationdomain.Rehydrate(snapshot)
		}
	}
	return nil, ErrNotFound
}

func (r *InvestigationRepository) List(_ context.Context, filter outbound.InvestigationFilter) ([]*investigationdomain.Investigation, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	items := make([]*investigationdomain.Investigation, 0, len(r.store.investigations))
	for _, snapshot := range r.store.investigations {
		if filter.IncidentID != "" && snapshot.IncidentID != filter.IncidentID {
			continue
		}
		if filter.ServiceID != "" && snapshot.ServiceID != filter.ServiceID {
			continue
		}
		if filter.Environment != "" && snapshot.Environment != filter.Environment {
			continue
		}
		if filter.Status != "" && snapshot.Status != filter.Status {
			continue
		}
		if filter.PackID != "" && !hasPack(snapshot.PackIDs, filter.PackID) {
			continue
		}
		item, err := investigationdomain.Rehydrate(snapshot)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return paginate(items, filter.Limit, filter.Offset), nil
}

func (r *InvestigationRepository) Update(_ context.Context, item *investigationdomain.Investigation) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.investigations[item.ID()]; !ok {
		return ErrNotFound
	}
	r.store.investigations[item.ID()] = item.Snapshot()
	return nil
}

func hasPack(items []investigationdomain.PackID, target investigationdomain.PackID) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
