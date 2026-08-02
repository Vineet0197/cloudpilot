package outbound

import (
	"context"

	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
)

type PolicyRepository interface {
	Save(ctx context.Context, policySet *policydomain.Set) error
	FindByID(ctx context.Context, id policydomain.ID) (*policydomain.Set, error)
	Default(ctx context.Context) (*policydomain.Set, error)
	List(ctx context.Context, filter PolicyFilter) ([]*policydomain.Set, error)
}

type PolicyFilter struct {
	Environment policydomain.Environment
	Limit       int
	Offset      int
}
