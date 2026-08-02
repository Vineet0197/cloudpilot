/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package observability

import (
	"context"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/common"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

func TestEvidenceCollectorCollectsMetricsAndLogsFromSignals(t *testing.T) {
	collector := NewEvidenceCollector(
		NewMetricReader(fakeMetricClient{}),
		NewLogReader(fakeLogClient{}, 10),
	)

	items, err := collector.Collect(context.Background(), outbound.EvidenceCollectionRequest{
		Service: validProfile(t),
		Packs:   []*packdomain.Pack{validPack(t)},
		Signals: map[string]string{
			"error_rate": "rate(http_requests_total[5m])",
			"logs":       `{service="checkout-api"} |= "error"`,
		},
	})
	if err != nil {
		t.Fatalf("Collect returned error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
}

func TestEvidenceCollectorSupportsObservabilitySignals(t *testing.T) {
	collector := NewEvidenceCollector(nil, nil)
	if !collector.Supports(context.Background(), outbound.EvidenceCollectionRequest{
		Service: validProfile(t),
		Signals: map[string]string{"error_rate": "up"},
	}) {
		t.Fatalf("Supports() = false, want true")
	}
}

type fakeMetricClient struct{}

func (fakeMetricClient) Query(context.Context, string) (common.MetricResult, error) {
	return common.MetricResult{
		Query: "up",
		Series: []common.MetricSeries{
			{Labels: map[string]string{"__name__": "up"}, Value: "1"},
		},
	}, nil
}

type fakeLogClient struct{}

func (fakeLogClient) Query(context.Context, string, int) (common.LogResult, error) {
	return common.LogResult{
		Query: `{service="checkout-api"} |= "error"`,
		Entries: []common.LogEntry{
			{Line: "dependency error"},
		},
	}, nil
}

func validProfile(t *testing.T) *servicedomain.Profile {
	t.Helper()
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "demo-us",
		Namespace:   "shopstack",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"observability"},
	})
	if err != nil {
		t.Fatalf("NewProfile returned error: %v", err)
	}
	return profile
}

func validPack(t *testing.T) *packdomain.Pack {
	t.Helper()
	pack, err := packdomain.New(packdomain.NewPackParams{
		ID:           "observability",
		Name:         "Observability",
		Version:      "1.0.0",
		Symptoms:     []string{"error_rate_spike"},
		Capabilities: []packdomain.Capability{"collect_evidence"},
		Workflow:     []packdomain.Step{"query_metrics"},
		PublicSafe:   true,
	})
	if err != nil {
		t.Fatalf("NewPack returned error: %v", err)
	}
	return pack
}
