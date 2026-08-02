/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package memory

import (
	"sync"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
	workflowdomain "github.com/Vineet0197/cloudpilot/internal/domain/workflow"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
)

var ErrNotFound = sharederrors.ErrNotFound

type Store struct {
	mu             sync.RWMutex
	incidents      map[incidentdomain.ID]incidentdomain.Snapshot
	investigations map[investigationdomain.ID]investigationdomain.Snapshot
	remediations   map[investigationdomain.ID][]remediationdomain.Snapshot
	users          map[userdomain.ID]userdomain.Snapshot
	workflowRuns   map[workflowdomain.RunID]workflowdomain.RunSnapshot
	workflowEvents map[workflowdomain.RunID][]workflowdomain.ProgressEventSnapshot
	subscribers    map[workflowdomain.RunID]map[chan workflowdomain.ProgressEvent]struct{}
}

func NewStore() *Store {
	return &Store{
		incidents:      map[incidentdomain.ID]incidentdomain.Snapshot{},
		investigations: map[investigationdomain.ID]investigationdomain.Snapshot{},
		remediations:   map[investigationdomain.ID][]remediationdomain.Snapshot{},
		users:          map[userdomain.ID]userdomain.Snapshot{},
		workflowRuns:   map[workflowdomain.RunID]workflowdomain.RunSnapshot{},
		workflowEvents: map[workflowdomain.RunID][]workflowdomain.ProgressEventSnapshot{},
		subscribers:    map[workflowdomain.RunID]map[chan workflowdomain.ProgressEvent]struct{}{},
	}
}

func (s *Store) Incidents() *IncidentRepository {
	return &IncidentRepository{store: s}
}

func (s *Store) Investigations() *InvestigationRepository {
	return &InvestigationRepository{store: s}
}

func (s *Store) Remediations() *RemediationRepository {
	return &RemediationRepository{store: s}
}

func (s *Store) Users() *UserRepository {
	return &UserRepository{store: s}
}

func (s *Store) WorkflowRuns() *WorkflowRunRepository {
	return &WorkflowRunRepository{store: s}
}

func (s *Store) ProgressEvents() *ProgressEventRepository {
	return &ProgressEventRepository{store: s}
}

func paginate[T any](items []T, limit int, offset int) []T {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []T{}
	}
	items = items[offset:]
	if limit <= 0 || limit >= len(items) {
		return items
	}
	return items[:limit]
}
