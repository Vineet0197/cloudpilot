/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package kubernetes

import (
	"context"
	"testing"

	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

func TestEvidenceCollectorSupportsKubernetesPack(t *testing.T) {
	collector := NewEvidenceCollector(fakeClient{})
	if !collector.Supports(context.Background(), outbound.EvidenceCollectionRequest{
		Service: validProfile(t),
		Packs:   []*packdomain.Pack{validPack(t, "kubernetes")},
	}) {
		t.Fatalf("Supports() = false, want true")
	}
}

func TestEvidenceCollectorCollectsWorkloadPodAndEventEvidence(t *testing.T) {
	collector := NewEvidenceCollector(fakeClient{
		workloads: []Workload{
			{
				Kind:                "Deployment",
				Name:                "checkout-api",
				Namespace:           "shopstack",
				Generation:          3,
				ObservedGeneration:  3,
				Replicas:            3,
				ReadyReplicas:       2,
				UpdatedReplicas:     3,
				UnavailableReplicas: 1,
			},
		},
		pods: []Pod{
			{Name: "checkout-api-1", Namespace: "shopstack", Phase: "Running", ReadyContainers: 1, TotalContainers: 1, RestartCount: 0},
			{Name: "checkout-api-2", Namespace: "shopstack", Phase: "Running", ReadyContainers: 0, TotalContainers: 1, RestartCount: 2},
		},
		events: []Event{
			{Type: "Warning", Reason: "Unhealthy", Object: "Pod/checkout-api-2", Message: "Readiness probe failed"},
		},
	})

	items, err := collector.Collect(context.Background(), outbound.EvidenceCollectionRequest{
		Service: validProfile(t),
		Packs:   []*packdomain.Pack{validPack(t, "kubernetes")},
	})
	if err != nil {
		t.Fatalf("Collect returned error: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("len(items) = %d, want 3", len(items))
	}
	if items[0].Severity() != "warning" {
		t.Fatalf("first evidence severity = %s, want warning", items[0].Severity())
	}
}

func TestSelectorStringIsStable(t *testing.T) {
	got := selectorString(map[string]string{"tier": "api", " app ": " checkout "})
	if got != "app=checkout,tier=api" {
		t.Fatalf("selectorString() = %q, want app=checkout,tier=api", got)
	}
}

type fakeClient struct {
	workloads []Workload
	pods      []Pod
	events    []Event
}

func (f fakeClient) ListWorkloads(context.Context, string, map[string]string) ([]Workload, error) {
	return f.workloads, nil
}

func (f fakeClient) ListPods(context.Context, string, map[string]string) ([]Pod, error) {
	return f.pods, nil
}

func (f fakeClient) ListEvents(context.Context, string, map[string]string) ([]Event, error) {
	return f.events, nil
}

func validProfile(t *testing.T) *servicedomain.Profile {
	t.Helper()
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "demo-us",
		Namespace:   "shopstack",
		Selectors: map[string]string{
			"app": "checkout-api",
		},
		PackIDs: []string{"kubernetes"},
	})
	if err != nil {
		t.Fatalf("NewProfile returned error: %v", err)
	}
	return profile
}

func validPack(t *testing.T, id packdomain.ID) *packdomain.Pack {
	t.Helper()
	pack, err := packdomain.New(packdomain.NewPackParams{
		ID:           id,
		Name:         "Kubernetes",
		Version:      "1.0.0",
		Symptoms:     []string{"pod_not_ready"},
		Capabilities: []packdomain.Capability{"collect_evidence"},
		Workflow:     []packdomain.Step{"collect_kubernetes_state"},
		PublicSafe:   true,
	})
	if err != nil {
		t.Fatalf("NewPack returned error: %v", err)
	}
	return pack
}
