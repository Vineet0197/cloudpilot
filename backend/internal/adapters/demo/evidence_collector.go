package demo

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type EvidenceCollector struct{}

var _ outbound.EvidenceCollector = (*EvidenceCollector)(nil)

func NewEvidenceCollector() *EvidenceCollector {
	return &EvidenceCollector{}
}

func (c *EvidenceCollector) Name() string {
	return "demo-fixture"
}

func (c *EvidenceCollector) Supports(context.Context, outbound.EvidenceCollectionRequest) bool {
	return true
}

func (c *EvidenceCollector) Collect(context.Context, outbound.EvidenceCollectionRequest) ([]investigation.Evidence, error) {
	items := []investigation.Evidence{}
	definitions := []investigation.NewEvidenceParams{
		{
			ID:         "ev-k8s-rollout",
			Source:     "Kubernetes",
			Query:      "deployment rollout and pod readiness",
			RawRef:     "demo://kubernetes/workload",
			Summary:    "Workload rollout happened shortly before the incident and new pods show intermittent readiness failures.",
			Severity:   investigation.SeverityWarning,
			Confidence: 0.86,
		},
		{
			ID:         "ev-logs-errors",
			Source:     "Logs",
			Query:      "configured service error log query",
			RawRef:     "demo://observability/logs",
			Summary:    "Service logs show repeated dependency connection errors during the alert window.",
			Severity:   investigation.SeverityCritical,
			Confidence: 0.94,
		},
		{
			ID:         "ev-metrics-error-rate",
			Source:     "Metrics",
			Query:      "configured service error-rate query",
			RawRef:     "demo://observability/metrics",
			Summary:    "Error rate increased significantly after the latest rollout.",
			Severity:   investigation.SeverityCritical,
			Confidence: 0.92,
		},
	}
	for _, definition := range definitions {
		item, err := investigation.NewEvidence(definition)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
