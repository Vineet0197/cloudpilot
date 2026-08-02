package outbound

import (
	"context"

	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
)

type PackRegistry interface {
	FindByID(ctx context.Context, id packdomain.ID) (*packdomain.Pack, error)
	List(ctx context.Context, filter PackFilter) ([]*packdomain.Pack, error)
	FindByCapability(ctx context.Context, capability packdomain.Capability) ([]*packdomain.Pack, error)
	FindBySymptom(ctx context.Context, symptom string) ([]*packdomain.Pack, error)
}

type PackFilter struct {
	PublicSafe   bool
	Capability   packdomain.Capability
	Symptom      string
	RequiredTool string
	Limit        int
	Offset       int
}
