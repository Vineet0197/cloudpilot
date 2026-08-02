package outbound

import (
	"context"
	"testing"

	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type serviceCatalogStub struct{}

func (serviceCatalogStub) FindByID(context.Context, servicedomain.ID) (*servicedomain.Profile, error) {
	return nil, nil
}

func (serviceCatalogStub) List(context.Context, ServiceFilter) ([]*servicedomain.Profile, error) {
	return nil, nil
}

func (serviceCatalogStub) Save(context.Context, *servicedomain.Profile) error {
	return nil
}

func TestServiceCatalogContract(t *testing.T) {
	var _ ServiceCatalog = serviceCatalogStub{}
}
