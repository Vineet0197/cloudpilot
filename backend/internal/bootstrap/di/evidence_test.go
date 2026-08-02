/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package di

import (
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
)

func TestBuildEvidenceCollectorsUsesConfigSelection(t *testing.T) {
	container := &Container{Config: &config.Config{
		Adapters: config.AdaptersConfig{
			Demo:          config.AdapterToggleConfig{Enabled: true},
			Kubernetes:    config.AdapterToggleConfig{Enabled: true},
			Observability: config.AdapterToggleConfig{Enabled: true},
		},
		Kubernetes: config.KubernetesConfig{
			KubectlBinary: "kubectl",
		},
	}}

	collectors := container.buildEvidenceCollectors()
	if len(collectors) != 1 {
		t.Fatalf("len(collectors) = %d, want one composite collector", len(collectors))
	}
	if collectors[0].Name() != "composite-evidence" {
		t.Fatalf("collector name = %q, want composite-evidence", collectors[0].Name())
	}
}

func TestBuildEvidenceCollectorsCanDisableAllCollectors(t *testing.T) {
	container := &Container{Config: &config.Config{}}
	if collectors := container.buildEvidenceCollectors(); len(collectors) != 0 {
		t.Fatalf("len(collectors) = %d, want 0", len(collectors))
	}
}
