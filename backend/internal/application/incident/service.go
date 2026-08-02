/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package incident

import (
	"context"
	"errors"
	"fmt"
	"strings"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
)

var (
	ErrMissingDependency = errors.New("missing incident use case dependency")
	ErrInvalidCommand    = errors.New("invalid incident command")
)

type Service struct {
	repository outbound.IncidentRepository
	clock      clock.Clock
	ids        ids.Generator
}

var _ inbound.IncidentUseCase = (*Service)(nil)

func NewService(deps Dependencies) (*Service, error) {
	if deps.Repository == nil {
		return nil, fmt.Errorf("%w: repository", ErrMissingDependency)
	}
	if deps.Clock == nil {
		deps.Clock = clock.SystemClock{}
	}
	if deps.IDs == nil {
		deps.IDs = ids.UUIDGenerator{}
	}
	return &Service{
		repository: deps.Repository,
		clock:      deps.Clock,
		ids:        deps.IDs,
	}, nil
}

func (s *Service) CreateIncident(ctx context.Context, command inbound.CreateIncidentCommand) (*incidentdomain.Incident, error) {
	id := command.ID
	if strings.TrimSpace(string(id)) == "" {
		id = incidentdomain.ID(s.ids.NewID("inc"))
	}
	created, err := incidentdomain.New(incidentdomain.NewIncidentParams{
		ID:          id,
		Title:       command.Title,
		Summary:     command.Summary,
		Source:      command.Source,
		Severity:    command.Severity,
		ServiceID:   command.ServiceID,
		Environment: command.Environment,
		TimeWindow:  command.TimeWindow,
		CreatedAt:   s.clock.Now(),
	})
	if err != nil {
		return nil, err
	}
	if err := s.repository.Save(ctx, created); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Service) GetIncident(ctx context.Context, query inbound.GetIncidentQuery) (*incidentdomain.Incident, error) {
	if strings.TrimSpace(string(query.ID)) == "" {
		return nil, fmt.Errorf("%w: incident id is required", ErrInvalidCommand)
	}
	return s.repository.FindByID(ctx, query.ID)
}

func (s *Service) ListIncidents(ctx context.Context, query inbound.ListIncidentsQuery) ([]*incidentdomain.Incident, error) {
	return s.repository.List(ctx, outbound.IncidentFilter{
		ServiceID:   query.ServiceID,
		Environment: query.Environment,
		Severity:    query.Severity,
		Status:      query.Status,
		Limit:       query.Limit,
		Offset:      query.Offset,
	})
}

func (s *Service) UpdateIncidentSeverity(ctx context.Context, command inbound.UpdateIncidentSeverityCommand) (*incidentdomain.Incident, error) {
	if strings.TrimSpace(command.Actor) == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	found, err := s.GetIncident(ctx, inbound.GetIncidentQuery{ID: command.ID})
	if err != nil {
		return nil, err
	}
	if err := found.ChangeSeverity(command.Severity, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repository.Update(ctx, found); err != nil {
		return nil, err
	}
	return found, nil
}

func (s *Service) CloseIncident(ctx context.Context, command inbound.CloseIncidentCommand) (*incidentdomain.Incident, error) {
	if strings.TrimSpace(command.Actor) == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	if strings.TrimSpace(command.Reason) == "" {
		return nil, fmt.Errorf("%w: close reason is required", ErrInvalidCommand)
	}
	found, err := s.GetIncident(ctx, inbound.GetIncidentQuery{ID: command.ID})
	if err != nil {
		return nil, err
	}
	if err := found.Close(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repository.Update(ctx, found); err != nil {
		return nil, err
	}
	return found, nil
}

func (s *Service) ReopenIncident(ctx context.Context, command inbound.ReopenIncidentCommand) (*incidentdomain.Incident, error) {
	if strings.TrimSpace(command.Actor) == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	if strings.TrimSpace(command.Reason) == "" {
		return nil, fmt.Errorf("%w: reopen reason is required", ErrInvalidCommand)
	}
	found, err := s.GetIncident(ctx, inbound.GetIncidentQuery{ID: command.ID})
	if err != nil {
		return nil, err
	}
	if err := found.Reopen(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repository.Update(ctx, found); err != nil {
		return nil, err
	}
	return found, nil
}
