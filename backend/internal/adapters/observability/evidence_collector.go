/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package observability

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

type EvidenceCollector struct {
	metrics outbound.MetricReader
	logs    outbound.LogReader
}

var _ outbound.EvidenceCollector = (*EvidenceCollector)(nil)

func NewEvidenceCollector(metrics outbound.MetricReader, logs outbound.LogReader) *EvidenceCollector {
	return &EvidenceCollector{
		metrics: metrics,
		logs:    logs,
	}
}

func (c *EvidenceCollector) Name() string {
	return "observability-readonly"
}

func (c *EvidenceCollector) Supports(_ context.Context, request outbound.EvidenceCollectionRequest) bool {
	if request.Service == nil {
		return false
	}
	if validation.CleanString(request.Signals["error_rate"]) != "" || validation.CleanString(request.Signals["logs"]) != "" {
		return true
	}
	for _, pack := range request.Packs {
		if pack != nil && pack.ID() == packdomain.ID("observability") && pack.HasCapability(packdomain.Capability("collect_evidence")) {
			return true
		}
	}
	return false
}

func (c *EvidenceCollector) Collect(ctx context.Context, request outbound.EvidenceCollectionRequest) ([]investigation.Evidence, error) {
	items := []investigation.Evidence{}

	if c.metrics != nil {
		query := validation.CleanString(request.Signals["error_rate"])
		if query != "" {
			metrics, err := c.metrics.QueryMetrics(ctx, request.Service, query)
			if err != nil {
				return nil, err
			}
			items = append(items, metrics...)
		}
	}
	if c.logs != nil {
		query := validation.CleanString(request.Signals["logs"])
		if query != "" {
			logs, err := c.logs.QueryLogs(ctx, request.Service, query)
			if err != nil {
				return nil, err
			}
			items = append(items, logs...)
		}
	}

	return items, nil
}
