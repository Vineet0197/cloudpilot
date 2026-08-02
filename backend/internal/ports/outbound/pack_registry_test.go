package outbound

import (
	"context"
	"testing"

	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
)

type packRegistryStub struct{}

func (packRegistryStub) FindByID(context.Context, packdomain.ID) (*packdomain.Pack, error) {
	return nil, nil
}

func (packRegistryStub) List(context.Context, PackFilter) ([]*packdomain.Pack, error) {
	return nil, nil
}

func (packRegistryStub) FindByCapability(context.Context, packdomain.Capability) ([]*packdomain.Pack, error) {
	return nil, nil
}

func (packRegistryStub) FindBySymptom(context.Context, string) ([]*packdomain.Pack, error) {
	return nil, nil
}

func TestPackRegistryContract(t *testing.T) {
	var _ PackRegistry = packRegistryStub{}
}
