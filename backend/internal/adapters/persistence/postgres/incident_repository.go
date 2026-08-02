/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package postgres

import (
	"context"
	"fmt"
	"strings"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type IncidentRepository struct {
	store *Store
}

var _ outbound.IncidentRepository = (*IncidentRepository)(nil)

func (r *IncidentRepository) Save(ctx context.Context, item *incidentdomain.Incident) error {
	snapshot := item.Snapshot()
	data, err := marshalJSON(snapshot)
	if err != nil {
		return err
	}
	_, err = r.store.db.ExecContext(ctx, `
INSERT INTO cloudpilot_incidents (id, service_id, environment, severity, status, created_at, updated_at, snapshot)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO UPDATE SET
  service_id = EXCLUDED.service_id,
  environment = EXCLUDED.environment,
  severity = EXCLUDED.severity,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at,
  snapshot = EXCLUDED.snapshot`,
		snapshot.ID, snapshot.ServiceID, snapshot.Environment, snapshot.Severity, snapshot.Status, snapshot.CreatedAt, snapshot.UpdatedAt, data)
	return err
}

func (r *IncidentRepository) FindByID(ctx context.Context, id incidentdomain.ID) (*incidentdomain.Incident, error) {
	var data []byte
	err := r.store.db.QueryRowContext(ctx, `SELECT snapshot FROM cloudpilot_incidents WHERE id = $1`, id).Scan(&data)
	if err != nil {
		return nil, mapNotFound(err)
	}
	var snapshot incidentdomain.Snapshot
	if err := unmarshalJSON(data, &snapshot); err != nil {
		return nil, err
	}
	return incidentdomain.Rehydrate(snapshot)
}

func (r *IncidentRepository) List(ctx context.Context, filter outbound.IncidentFilter) ([]*incidentdomain.Incident, error) {
	where, args := incidentWhere(filter)
	suffix, args := appendLimitOffset(args, filter.Limit, filter.Offset)
	rows, err := r.store.db.QueryContext(ctx, `SELECT snapshot FROM cloudpilot_incidents`+where+` ORDER BY created_at DESC`+suffix, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []*incidentdomain.Incident{}
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var snapshot incidentdomain.Snapshot
		if err := unmarshalJSON(data, &snapshot); err != nil {
			return nil, err
		}
		item, err := incidentdomain.Rehydrate(snapshot)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *IncidentRepository) Update(ctx context.Context, item *incidentdomain.Incident) error {
	existing, err := r.FindByID(ctx, item.ID())
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	return r.Save(ctx, item)
}

func incidentWhere(filter outbound.IncidentFilter) (string, []any) {
	clauses := []string{}
	args := []any{}
	add := func(column string, value any) {
		args = append(args, value)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", column, len(args)))
	}
	if filter.ServiceID != "" {
		add("service_id", filter.ServiceID)
	}
	if filter.Environment != "" {
		add("environment", filter.Environment)
	}
	if filter.Severity != "" {
		add("severity", filter.Severity)
	}
	if filter.Status != "" {
		add("status", filter.Status)
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}
