/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package memory

import (
	"context"

	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type RemediationRepository struct {
	store *Store
}

var _ outbound.RemediationRepository = (*RemediationRepository)(nil)

func (r *RemediationRepository) Save(_ context.Context, investigationID investigationdomain.ID, plans []*remediationdomain.Plan) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.remediations[investigationID] = planSnapshots(plans)
	return nil
}

func (r *RemediationRepository) FindByInvestigationID(_ context.Context, investigationID investigationdomain.ID) ([]*remediationdomain.Plan, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	snapshots, ok := r.store.remediations[investigationID]
	if !ok {
		return []*remediationdomain.Plan{}, nil
	}
	return plansFromSnapshots(snapshots)
}

func (r *RemediationRepository) FindAction(_ context.Context, actionID remediationdomain.ActionID) (outbound.RemediationActionRef, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	for investigationID, snapshots := range r.store.remediations {
		plans, err := plansFromSnapshots(snapshots)
		if err != nil {
			return outbound.RemediationActionRef{}, err
		}
		for _, plan := range plans {
			action, ok := plan.Action(actionID)
			if ok {
				return outbound.RemediationActionRef{
					InvestigationID: investigationID,
					Plan:            plan,
					Action:          action,
				}, nil
			}
		}
	}
	return outbound.RemediationActionRef{}, ErrNotFound
}

func (r *RemediationRepository) UpdatePlan(_ context.Context, investigationID investigationdomain.ID, plan *remediationdomain.Plan) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	snapshots, ok := r.store.remediations[investigationID]
	if !ok {
		return ErrNotFound
	}
	for index, snapshot := range snapshots {
		if snapshot.ID == plan.ID() {
			snapshots[index] = plan.Snapshot()
			r.store.remediations[investigationID] = snapshots
			return nil
		}
	}
	return ErrNotFound
}

func planSnapshots(plans []*remediationdomain.Plan) []remediationdomain.Snapshot {
	result := make([]remediationdomain.Snapshot, 0, len(plans))
	for _, plan := range plans {
		if plan != nil {
			result = append(result, plan.Snapshot())
		}
	}
	return result
}

func plansFromSnapshots(snapshots []remediationdomain.Snapshot) ([]*remediationdomain.Plan, error) {
	result := make([]*remediationdomain.Plan, 0, len(snapshots))
	for _, snapshot := range snapshots {
		plan, err := remediationdomain.Rehydrate(snapshot)
		if err != nil {
			return nil, err
		}
		result = append(result, plan)
	}
	return result, nil
}
