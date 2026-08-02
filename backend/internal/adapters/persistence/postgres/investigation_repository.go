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
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type InvestigationRepository struct {
	store *Store
}

var _ outbound.InvestigationRepository = (*InvestigationRepository)(nil)

func (r *InvestigationRepository) Save(ctx context.Context, item *investigationdomain.Investigation) error {
	return r.save(ctx, item)
}

func (r *InvestigationRepository) Update(ctx context.Context, item *investigationdomain.Investigation) error {
	existing, err := r.FindByID(ctx, item.ID())
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	return r.save(ctx, item)
}

func (r *InvestigationRepository) save(ctx context.Context, item *investigationdomain.Investigation) error {
	snapshot := item.Snapshot()
	record := investigationRecordFromSnapshot(snapshot)
	data, err := marshalJSON(record)
	if err != nil {
		return err
	}
	_, err = r.store.db.ExecContext(ctx, `
INSERT INTO cloudpilot_investigations (id, incident_id, service_id, environment, status, started_at, updated_at, snapshot)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO UPDATE SET
  incident_id = EXCLUDED.incident_id,
  service_id = EXCLUDED.service_id,
  environment = EXCLUDED.environment,
  status = EXCLUDED.status,
  updated_at = EXCLUDED.updated_at,
  snapshot = EXCLUDED.snapshot`,
		snapshot.ID, snapshot.IncidentID, snapshot.ServiceID, snapshot.Environment, snapshot.Status, snapshot.StartedAt, snapshot.UpdatedAt, data)
	return err
}

func (r *InvestigationRepository) FindByID(ctx context.Context, id investigationdomain.ID) (*investigationdomain.Investigation, error) {
	return r.findOne(ctx, `SELECT snapshot FROM cloudpilot_investigations WHERE id = $1`, id)
}

func (r *InvestigationRepository) FindByIncidentID(ctx context.Context, id incidentdomain.ID) (*investigationdomain.Investigation, error) {
	return r.findOne(ctx, `SELECT snapshot FROM cloudpilot_investigations WHERE incident_id = $1 ORDER BY started_at DESC LIMIT 1`, id)
}

func (r *InvestigationRepository) List(ctx context.Context, filter outbound.InvestigationFilter) ([]*investigationdomain.Investigation, error) {
	where, args := investigationWhere(filter)
	suffix, args := appendLimitOffset(args, filter.Limit, filter.Offset)
	rows, err := r.store.db.QueryContext(ctx, `SELECT snapshot FROM cloudpilot_investigations`+where+` ORDER BY started_at DESC`+suffix, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []*investigationdomain.Investigation{}
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		item, err := investigationFromJSON(data)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *InvestigationRepository) findOne(ctx context.Context, query string, args ...any) (*investigationdomain.Investigation, error) {
	var data []byte
	err := r.store.db.QueryRowContext(ctx, query, args...).Scan(&data)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return investigationFromJSON(data)
}

func investigationFromJSON(data []byte) (*investigationdomain.Investigation, error) {
	var record investigationRecord
	if err := unmarshalJSON(data, &record); err != nil {
		return nil, err
	}
	snapshot, err := record.snapshot()
	if err != nil {
		return nil, err
	}
	return investigationdomain.Rehydrate(snapshot)
}

func investigationWhere(filter outbound.InvestigationFilter) (string, []any) {
	clauses := []string{}
	args := []any{}
	add := func(column string, value any) {
		args = append(args, value)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", column, len(args)))
	}
	if filter.IncidentID != "" {
		add("incident_id", filter.IncidentID)
	}
	if filter.ServiceID != "" {
		add("service_id", filter.ServiceID)
	}
	if filter.Environment != "" {
		add("environment", filter.Environment)
	}
	if filter.Status != "" {
		add("status", filter.Status)
	}
	if filter.PackID != "" {
		args = append(args, string(filter.PackID))
		clauses = append(clauses, fmt.Sprintf("snapshot->'pack_ids' ? $%d", len(args)))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}
