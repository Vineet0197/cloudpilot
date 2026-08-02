/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package gitops

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type EvidenceCollector struct {
	reader outbound.ChangeReader
}

var _ outbound.EvidenceCollector = (*EvidenceCollector)(nil)

func NewEvidenceCollector(reader outbound.ChangeReader) *EvidenceCollector {
	return &EvidenceCollector{reader: reader}
}

func (c *EvidenceCollector) Name() string {
	return "gitops-readonly"
}

func (c *EvidenceCollector) Supports(_ context.Context, request outbound.EvidenceCollectionRequest) bool {
	if c.reader == nil || request.Service == nil {
		return false
	}
	for _, pack := range request.Packs {
		if pack != nil && pack.ID() == packdomain.ID("gitops") && pack.HasCapability(packdomain.Capability("collect_evidence")) {
			return true
		}
	}
	return false
}

func (c *EvidenceCollector) Collect(ctx context.Context, request outbound.EvidenceCollectionRequest) ([]investigation.Evidence, error) {
	return c.reader.RecentChanges(ctx, request.Service)
}
