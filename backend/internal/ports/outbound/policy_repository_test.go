package outbound

import (
	"context"
	"testing"

	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
)

type policyRepositoryStub struct{}

func (policyRepositoryStub) Save(context.Context, *policydomain.Set) error {
	return nil
}

func (policyRepositoryStub) FindByID(context.Context, policydomain.ID) (*policydomain.Set, error) {
	return nil, nil
}

func (policyRepositoryStub) Default(context.Context) (*policydomain.Set, error) {
	return nil, nil
}

func (policyRepositoryStub) List(context.Context, PolicyFilter) ([]*policydomain.Set, error) {
	return nil, nil
}

func TestPolicyRepositoryContract(t *testing.T) {
	var _ PolicyRepository = policyRepositoryStub{}
}
