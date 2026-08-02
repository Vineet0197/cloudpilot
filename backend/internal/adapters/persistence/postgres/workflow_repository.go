/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package postgres

import (
	"context"

	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	workflowdomain "github.com/Vineet0197/cloudpilot/internal/domain/workflow"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type WorkflowRunRepository struct {
	store *Store
}

var _ outbound.WorkflowRunRepository = (*WorkflowRunRepository)(nil)

func (r *WorkflowRunRepository) Save(ctx context.Context, run *workflowdomain.Run) error {
	return r.save(ctx, run)
}

func (r *WorkflowRunRepository) Update(ctx context.Context, run *workflowdomain.Run) error {
	existing, err := r.FindByID(ctx, run.ID())
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	return r.save(ctx, run)
}

func (r *WorkflowRunRepository) save(ctx context.Context, run *workflowdomain.Run) error {
	snapshot := run.Snapshot()
	data, err := marshalJSON(snapshot)
	if err != nil {
		return err
	}
	_, err = r.store.db.ExecContext(ctx, `
INSERT INTO cloudpilot_workflow_runs (id, investigation_id, status, current_step, started_at, updated_at, snapshot)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (id) DO UPDATE SET
  investigation_id = EXCLUDED.investigation_id,
  status = EXCLUDED.status,
  current_step = EXCLUDED.current_step,
  updated_at = EXCLUDED.updated_at,
  snapshot = EXCLUDED.snapshot`,
		snapshot.ID, snapshot.InvestigationID, snapshot.Status, snapshot.CurrentStep, snapshot.StartedAt, snapshot.UpdatedAt, data)
	return err
}

func (r *WorkflowRunRepository) FindByID(ctx context.Context, id workflowdomain.RunID) (*workflowdomain.Run, error) {
	var data []byte
	err := r.store.db.QueryRowContext(ctx, `SELECT snapshot FROM cloudpilot_workflow_runs WHERE id = $1`, id).Scan(&data)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return workflowRunFromJSON(data)
}

func (r *WorkflowRunRepository) FindLatestByInvestigationID(ctx context.Context, id investigationdomain.ID) (*workflowdomain.Run, error) {
	var data []byte
	err := r.store.db.QueryRowContext(ctx, `
SELECT snapshot FROM cloudpilot_workflow_runs
WHERE investigation_id = $1
ORDER BY started_at DESC
LIMIT 1`, id).Scan(&data)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return workflowRunFromJSON(data)
}

func workflowRunFromJSON(data []byte) (*workflowdomain.Run, error) {
	var snapshot workflowdomain.RunSnapshot
	if err := unmarshalJSON(data, &snapshot); err != nil {
		return nil, err
	}
	return workflowdomain.RehydrateRun(snapshot)
}

type ProgressEventRepository struct {
	store *Store
}

var _ outbound.ProgressEventRepository = (*ProgressEventRepository)(nil)

func (r *ProgressEventRepository) Append(ctx context.Context, event workflowdomain.ProgressEvent) error {
	snapshot := event.Snapshot()
	data, err := marshalJSON(snapshot)
	if err != nil {
		return err
	}
	_, err = r.store.db.ExecContext(ctx, `
INSERT INTO cloudpilot_progress_events (id, run_id, step, status, created_at, snapshot)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO NOTHING`,
		snapshot.ID, snapshot.RunID, snapshot.Step, snapshot.Status, snapshot.CreatedAt, data)
	if err != nil {
		return err
	}
	r.publish(event)
	return nil
}

func (r *ProgressEventRepository) ListByRunID(ctx context.Context, runID workflowdomain.RunID) ([]workflowdomain.ProgressEvent, error) {
	rows, err := r.store.db.QueryContext(ctx, `
SELECT snapshot FROM cloudpilot_progress_events
WHERE run_id = $1
ORDER BY created_at ASC`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []workflowdomain.ProgressEvent{}
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var snapshot workflowdomain.ProgressEventSnapshot
		if err := unmarshalJSON(data, &snapshot); err != nil {
			return nil, err
		}
		event, err := workflowdomain.RehydrateProgressEvent(snapshot)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (r *ProgressEventRepository) Subscribe(ctx context.Context, runID workflowdomain.RunID) (<-chan workflowdomain.ProgressEvent, func(), error) {
	ch := make(chan workflowdomain.ProgressEvent, 16)
	r.store.mu.Lock()
	if _, ok := r.store.subscribers[runID]; !ok {
		r.store.subscribers[runID] = map[chan workflowdomain.ProgressEvent]struct{}{}
	}
	r.store.subscribers[runID][ch] = struct{}{}
	r.store.mu.Unlock()

	unsubscribe := func() {
		r.store.mu.Lock()
		defer r.store.mu.Unlock()
		if subscribers, ok := r.store.subscribers[runID]; ok {
			delete(subscribers, ch)
			if len(subscribers) == 0 {
				delete(r.store.subscribers, runID)
			}
		}
	}
	go func() {
		<-ctx.Done()
		unsubscribe()
		close(ch)
	}()
	return ch, unsubscribe, nil
}

func (r *ProgressEventRepository) publish(event workflowdomain.ProgressEvent) {
	r.store.mu.RLock()
	subscribers := make([]chan workflowdomain.ProgressEvent, 0, len(r.store.subscribers[event.RunID()]))
	for subscriber := range r.store.subscribers[event.RunID()] {
		subscribers = append(subscribers, subscriber)
	}
	r.store.mu.RUnlock()
	for _, subscriber := range subscribers {
		select {
		case subscriber <- event:
		default:
		}
	}
}
