package inbound

import (
	"context"

	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type ServiceUseCase interface {
	RegisterService(ctx context.Context, cmd RegisterServiceCommand) (*servicedomain.Profile, error)
	GetService(ctx context.Context, query GetServiceQuery) (*servicedomain.Profile, error)
	ListServices(ctx context.Context, query ListServicesQuery) ([]*servicedomain.Profile, error)
}

type RegisterServiceCommand struct {
	Principal   *Principal
	ID          servicedomain.ID
	Name        string
	Environment servicedomain.Environment
	Namespace   string
	Selectors   map[string]string
	PackIDs     []string
	Signals     map[string]string
	Metadata    map[string]string
}

type GetServiceQuery struct {
	Principal *Principal
	ID        servicedomain.ID
}

type ListServicesQuery struct {
	Principal   *Principal
	Environment servicedomain.Environment
	Namespace   string
	PackID      string
	Limit       int
	Offset      int
}
