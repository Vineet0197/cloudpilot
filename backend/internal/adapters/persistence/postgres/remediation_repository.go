/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package postgres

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

func (r *RemediationRepository) Save(ctx context.Context, investigationID investigationdomain.ID, plans []*remediationdomain.Plan) error {
	data, err := marshalJSON(remediationRecordFromPlans(plans))
	if err != nil {
		return err
	}
	_, err = r.store.db.ExecContext(ctx, `
INSERT INTO cloudpilot_remediations (investigation_id, snapshot, updated_at)
VALUES ($1, $2, now())
ON CONFLICT (investigation_id) DO UPDATE SET
  snapshot = EXCLUDED.snapshot,
  updated_at = now()`,
		investigationID, data)
	return err
}

func (r *RemediationRepository) FindByInvestigationID(ctx context.Context, investigationID investigationdomain.ID) ([]*remediationdomain.Plan, error) {
	var data []byte
	err := r.store.db.QueryRowContext(ctx, `SELECT snapshot FROM cloudpilot_remediations WHERE investigation_id = $1`, investigationID).Scan(&data)
	if err != nil {
		if mapNotFound(err) == ErrNotFound {
			return []*remediationdomain.Plan{}, nil
		}
		return nil, err
	}
	return plansFromJSON(data)
}

func (r *RemediationRepository) FindAction(ctx context.Context, actionID remediationdomain.ActionID) (outbound.RemediationActionRef, error) {
	rows, err := r.store.db.QueryContext(ctx, `SELECT investigation_id, snapshot FROM cloudpilot_remediations`)
	if err != nil {
		return outbound.RemediationActionRef{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var investigationID investigationdomain.ID
		var data []byte
		if err := rows.Scan(&investigationID, &data); err != nil {
			return outbound.RemediationActionRef{}, err
		}
		plans, err := plansFromJSON(data)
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
	if err := rows.Err(); err != nil {
		return outbound.RemediationActionRef{}, err
	}
	return outbound.RemediationActionRef{}, ErrNotFound
}

func (r *RemediationRepository) UpdatePlan(ctx context.Context, investigationID investigationdomain.ID, plan *remediationdomain.Plan) error {
	plans, err := r.FindByInvestigationID(ctx, investigationID)
	if err != nil {
		return err
	}
	if len(plans) == 0 {
		return ErrNotFound
	}
	for index, existing := range plans {
		if existing.ID() == plan.ID() {
			plans[index] = plan
			return r.Save(ctx, investigationID, plans)
		}
	}
	return ErrNotFound
}

func plansFromJSON(data []byte) ([]*remediationdomain.Plan, error) {
	var record remediationRecord
	if err := unmarshalJSON(data, &record); err != nil {
		return nil, err
	}
	return record.plans()
}
