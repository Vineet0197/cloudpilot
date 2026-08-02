package outbound

import (
	"context"

	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type ServiceCatalog interface {
	FindByID(ctx context.Context, id servicedomain.ID) (*servicedomain.Profile, error)
	List(ctx context.Context, filter ServiceFilter) ([]*servicedomain.Profile, error)
	Save(ctx context.Context, profile *servicedomain.Profile) error
}

type ServiceFilter struct {
	Environment servicedomain.Environment
	Namespace   string
	PackID      string
	Selector    map[string]string
	Limit       int
	Offset      int
}
