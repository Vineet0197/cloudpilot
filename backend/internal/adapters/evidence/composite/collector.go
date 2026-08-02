/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package composite

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type Collector struct {
	collectors []outbound.EvidenceCollector
}

var _ outbound.EvidenceCollector = (*Collector)(nil)

func NewCollector(collectors ...outbound.EvidenceCollector) *Collector {
	filtered := make([]outbound.EvidenceCollector, 0, len(collectors))
	for _, collector := range collectors {
		if collector != nil {
			filtered = append(filtered, collector)
		}
	}
	return &Collector{collectors: filtered}
}

func (c *Collector) Name() string {
	return "composite-evidence"
}

func (c *Collector) Supports(ctx context.Context, request outbound.EvidenceCollectionRequest) bool {
	for _, collector := range c.collectors {
		if collector.Supports(ctx, request) {
			return true
		}
	}
	return false
}

func (c *Collector) Collect(ctx context.Context, request outbound.EvidenceCollectionRequest) ([]investigation.Evidence, error) {
	result := []investigation.Evidence{}
	seen := map[investigation.EvidenceID]struct{}{}

	for _, collector := range c.collectors {
		if !collector.Supports(ctx, request) {
			continue
		}
		items, err := collector.Collect(ctx, request)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if _, ok := seen[item.ID()]; ok {
				continue
			}
			seen[item.ID()] = struct{}{}
			result = append(result, item)
		}
	}

	return result, nil
}
