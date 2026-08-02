/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package memory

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

func (r *WorkflowRunRepository) Save(_ context.Context, run *workflowdomain.Run) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.workflowRuns[run.ID()] = run.Snapshot()
	return nil
}

func (r *WorkflowRunRepository) Update(_ context.Context, run *workflowdomain.Run) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.workflowRuns[run.ID()]; !ok {
		return ErrNotFound
	}
	r.store.workflowRuns[run.ID()] = run.Snapshot()
	return nil
}

func (r *WorkflowRunRepository) FindByID(_ context.Context, id workflowdomain.RunID) (*workflowdomain.Run, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	snapshot, ok := r.store.workflowRuns[id]
	if !ok {
		return nil, ErrNotFound
	}
	return workflowdomain.RehydrateRun(snapshot)
}

func (r *WorkflowRunRepository) FindLatestByInvestigationID(_ context.Context, id investigationdomain.ID) (*workflowdomain.Run, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	var latest workflowdomain.RunSnapshot
	found := false
	for _, snapshot := range r.store.workflowRuns {
		if snapshot.InvestigationID != id {
			continue
		}
		if !found || snapshot.StartedAt.After(latest.StartedAt) {
			latest = snapshot
			found = true
		}
	}
	if !found {
		return nil, ErrNotFound
	}
	return workflowdomain.RehydrateRun(latest)
}

type ProgressEventRepository struct {
	store *Store
}

var _ outbound.ProgressEventRepository = (*ProgressEventRepository)(nil)

func (r *ProgressEventRepository) Append(_ context.Context, event workflowdomain.ProgressEvent) error {
	r.store.mu.Lock()
	r.store.workflowEvents[event.RunID()] = append(r.store.workflowEvents[event.RunID()], event.Snapshot())
	subscribers := make([]chan workflowdomain.ProgressEvent, 0, len(r.store.subscribers[event.RunID()]))
	for subscriber := range r.store.subscribers[event.RunID()] {
		subscribers = append(subscribers, subscriber)
	}
	r.store.mu.Unlock()

	for _, subscriber := range subscribers {
		select {
		case subscriber <- event:
		default:
		}
	}
	return nil
}

func (r *ProgressEventRepository) ListByRunID(_ context.Context, runID workflowdomain.RunID) ([]workflowdomain.ProgressEvent, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	snapshots, ok := r.store.workflowEvents[runID]
	if !ok {
		return []workflowdomain.ProgressEvent{}, nil
	}
	events := make([]workflowdomain.ProgressEvent, 0, len(snapshots))
	for _, snapshot := range snapshots {
		event, err := workflowdomain.RehydrateProgressEvent(snapshot)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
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
