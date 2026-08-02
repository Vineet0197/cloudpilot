/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package gitops

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

func TestEvidenceCollectorSupportsGitOpsPack(t *testing.T) {
	collector := NewEvidenceCollector(fakeReader{})
	if !collector.Supports(context.Background(), outboundRequest(t)) {
		t.Fatalf("Supports() = false, want true")
	}
}

func TestEvidenceCollectorDelegatesToReader(t *testing.T) {
	collector := NewEvidenceCollector(fakeReader{})
	items, err := collector.Collect(context.Background(), outboundRequest(t))
	if err != nil {
		t.Fatalf("Collect returned error: %v", err)
	}
	if len(items) != 1 || items[0].Source() != "GitOps" {
		t.Fatalf("items = %#v, want one GitOps evidence item", items)
	}
}

type fakeReader struct{}

func (fakeReader) RecentChanges(context.Context, *servicedomain.Profile) ([]investigation.Evidence, error) {
	item, err := investigation.NewEvidence(investigation.NewEvidenceParams{
		ID:         "ev-gitops",
		Source:     "GitOps",
		Summary:    "recent change",
		Severity:   investigation.SeverityInfo,
		Confidence: 0.5,
	})
	if err != nil {
		return nil, err
	}
	return []investigation.Evidence{item}, nil
}

func outboundRequest(t *testing.T) outbound.EvidenceCollectionRequest {
	t.Helper()
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "demo-us",
		Namespace:   "shopstack",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"gitops"},
	})
	if err != nil {
		t.Fatalf("NewProfile returned error: %v", err)
	}
	pack, err := packdomain.New(packdomain.NewPackParams{
		ID:           "gitops",
		Name:         "GitOps",
		Version:      "1.0.0",
		Symptoms:     []string{"recent_rollout"},
		Capabilities: []packdomain.Capability{"collect_evidence"},
		Workflow:     []packdomain.Step{"inspect_recent_changes"},
		PublicSafe:   true,
	})
	if err != nil {
		t.Fatalf("NewPack returned error: %v", err)
	}
	return outbound.EvidenceCollectionRequest{
		Service: profile,
		Packs:   []*packdomain.Pack{pack},
	}
}
