package outbound

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
)

type evidenceCollectorStub struct{}

func (evidenceCollectorStub) Name() string {
	return "stub"
}

func (evidenceCollectorStub) Supports(context.Context, EvidenceCollectionRequest) bool {
	return true
}

func (evidenceCollectorStub) Collect(context.Context, EvidenceCollectionRequest) ([]investigation.Evidence, error) {
	return nil, nil
}

func TestEvidenceCollectorContract(t *testing.T) {
	var _ EvidenceCollector = evidenceCollectorStub{}
}
