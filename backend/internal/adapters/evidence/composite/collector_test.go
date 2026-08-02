/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package composite

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

func TestCollectorCombinesSupportedCollectorsAndDeduplicates(t *testing.T) {
	collector := NewCollector(
		fakeCollector{supported: true, ids: []investigation.EvidenceID{"ev-1", "ev-2"}},
		fakeCollector{supported: false, ids: []investigation.EvidenceID{"ignored"}},
		fakeCollector{supported: true, ids: []investigation.EvidenceID{"ev-2", "ev-3"}},
	)

	items, err := collector.Collect(context.Background(), outbound.EvidenceCollectionRequest{})
	if err != nil {
		t.Fatalf("Collect returned error: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("len(items) = %d, want 3", len(items))
	}
}

type fakeCollector struct {
	supported bool
	ids       []investigation.EvidenceID
}

func (f fakeCollector) Name() string { return "fake" }

func (f fakeCollector) Supports(context.Context, outbound.EvidenceCollectionRequest) bool {
	return f.supported
}

func (f fakeCollector) Collect(context.Context, outbound.EvidenceCollectionRequest) ([]investigation.Evidence, error) {
	items := make([]investigation.Evidence, 0, len(f.ids))
	for _, id := range f.ids {
		item, err := investigation.NewEvidence(investigation.NewEvidenceParams{
			ID:         id,
			Source:     "test",
			Summary:    "test evidence",
			Severity:   investigation.SeverityInfo,
			Confidence: 0.5,
		})
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
