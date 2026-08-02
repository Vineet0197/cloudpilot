package service

import (
	"context"
	"errors"
	"fmt"

	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

var (
	ErrInvalidCommand = errors.New("invalid service command")
	ErrForbidden      = errors.New("service access forbidden")
)

type Service struct {
	catalog outbound.ServiceCatalog
	users   outbound.UserRepository
}

type Dependencies struct {
	Catalog outbound.ServiceCatalog
	Users   outbound.UserRepository
}

func NewService(deps Dependencies) (*Service, error) {
	if deps.Catalog == nil {
		return nil, fmt.Errorf("%w: service catalog is required", ErrInvalidCommand)
	}
	if deps.Users == nil {
		return nil, fmt.Errorf("%w: user repository is required", ErrInvalidCommand)
	}
	return &Service{catalog: deps.Catalog, users: deps.Users}, nil
}

func (s *Service) RegisterService(ctx context.Context, cmd inbound.RegisterServiceCommand) (*servicedomain.Profile, error) {
	if cmd.Principal == nil {
		return nil, ErrForbidden
	}
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          cmd.ID,
		Name:        cmd.Name,
		Environment: cmd.Environment,
		Namespace:   cmd.Namespace,
		Selectors:   cmd.Selectors,
		PackIDs:     cmd.PackIDs,
		Signals:     cmd.Signals,
		Metadata:    withOwnerMetadata(cmd.Metadata, cmd.Principal.Email),
	})
	if err != nil {
		return nil, err
	}
	if err := s.catalog.Save(ctx, profile); err != nil {
		return nil, err
	}
	if err := s.users.AddServiceID(ctx, cmd.Principal.ID, string(profile.ID())); err != nil {
		return nil, err
	}
	return profile, nil
}

func (s *Service) GetService(ctx context.Context, query inbound.GetServiceQuery) (*servicedomain.Profile, error) {
	profile, err := s.catalog.FindByID(ctx, query.ID)
	if err != nil {
		return nil, err
	}
	if !canAccess(query.Principal, string(profile.ID())) {
		return nil, ErrForbidden
	}
	return profile, nil
}

func (s *Service) ListServices(ctx context.Context, query inbound.ListServicesQuery) ([]*servicedomain.Profile, error) {
	items, err := s.catalog.List(ctx, outbound.ServiceFilter{
		Environment: query.Environment,
		Namespace:   query.Namespace,
		PackID:      query.PackID,
		Limit:       query.Limit,
		Offset:      query.Offset,
	})
	if err != nil {
		return nil, err
	}
	if query.Principal == nil || query.Principal.Role == userdomain.RoleAdmin {
		return items, nil
	}
	allowed := map[string]struct{}{}
	for _, serviceID := range query.Principal.ServiceIDs {
		allowed[serviceID] = struct{}{}
	}
	result := make([]*servicedomain.Profile, 0, len(items))
	for _, item := range items {
		if _, ok := allowed[string(item.ID())]; ok {
			result = append(result, item)
		}
	}
	return result, nil
}

func canAccess(principal *inbound.Principal, serviceID string) bool {
	if principal == nil || principal.Role == userdomain.RoleAdmin {
		return true
	}
	for _, allowed := range principal.ServiceIDs {
		if allowed == serviceID {
			return true
		}
	}
	return false
}

func withOwnerMetadata(metadata map[string]string, owner string) map[string]string {
	result := validation.CleanMap(metadata)
	if owner != "" {
		result["owner"] = owner
	}
	return result
}

func IsConflict(err error) bool {
	return errors.Is(err, sharederrors.ErrAlreadyExists)
}
