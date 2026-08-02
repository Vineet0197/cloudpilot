package pack

import (
	"errors"
	"testing"
)

func TestNewPackCreatesValidPack(t *testing.T) {
	pack, err := New(NewPackParams{
		ID:            "kubernetes",
		Name:          "Kubernetes Workload Pack",
		Version:       "1.0.0",
		Description:   "Collects workload health signals.",
		Symptoms:      []string{"pod_not_ready", "rollout_regression", "pod_not_ready"},
		RequiredTools: []string{"kubernetes.read"},
		Capabilities:  []Capability{"collect_evidence", "verify_recovery"},
		Workflow:      []Step{"collect_kubernetes_state", "inspect_events"},
		PublicSafe:    true,
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if !pack.SupportsSymptom("pod_not_ready") {
		t.Fatalf("expected pack to support pod_not_ready")
	}
	if !pack.HasCapability("collect_evidence") {
		t.Fatalf("expected pack to have collect_evidence capability")
	}
	if len(pack.Symptoms()) != 2 {
		t.Fatalf("symptoms = %d, want 2", len(pack.Symptoms()))
	}
}

func TestNewPackRejectsMissingWorkflow(t *testing.T) {
	_, err := New(NewPackParams{
		ID:           "kubernetes",
		Name:         "Kubernetes Workload Pack",
		Version:      "1.0.0",
		Symptoms:     []string{"pod_not_ready"},
		Capabilities: []Capability{"collect_evidence"},
	})
	if !errors.Is(err, ErrInvalidPack) {
		t.Fatalf("err = %v, want ErrInvalidPack", err)
	}
}

func TestPackSnapshotIsDefensive(t *testing.T) {
	pack, err := New(NewPackParams{
		ID:           "kubernetes",
		Name:         "Kubernetes Workload Pack",
		Version:      "1.0.0",
		Symptoms:     []string{"pod_not_ready"},
		Capabilities: []Capability{"collect_evidence"},
		Workflow:     []Step{"collect_kubernetes_state"},
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	snapshot := pack.Snapshot()
	snapshot.Symptoms[0] = "mutated"

	if pack.Symptoms()[0] != "pod_not_ready" {
		t.Fatalf("pack symptoms were mutated through snapshot")
	}
}
