/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package registry

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

func TestLoadServiceCatalogFromConfig(t *testing.T) {
	catalog, err := LoadServiceCatalog(filepath.Join("..", "..", "configs", "services"))
	if err != nil {
		t.Fatalf("LoadServiceCatalog returned error: %v", err)
	}

	profile, err := catalog.FindByID(context.Background(), "checkout-api")
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if profile.Namespace() != "shopstack" {
		t.Fatalf("namespace = %s, want shopstack", profile.Namespace())
	}

	items, err := catalog.List(context.Background(), outbound.ServiceFilter{PackID: "kubernetes"})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("service count = %d, want 2", len(items))
	}
}

func TestServiceCatalogReturnsDefensiveCopies(t *testing.T) {
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "prod-us",
		Namespace:   "shopstack",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"kubernetes"},
	})
	if err != nil {
		t.Fatalf("NewProfile returned error: %v", err)
	}
	catalog := NewServiceCatalog(profile)

	found, err := catalog.FindByID(context.Background(), "checkout-api")
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	snapshot := found.Snapshot()
	snapshot.Selectors["app"] = "mutated"

	foundAgain, err := catalog.FindByID(context.Background(), "checkout-api")
	if err != nil {
		t.Fatalf("FindByID second returned error: %v", err)
	}
	if foundAgain.Selectors()["app"] != "checkout-api" {
		t.Fatalf("catalog item was mutated through returned profile")
	}
}

func TestLoadPackRegistryFromConfig(t *testing.T) {
	registry, err := LoadPackRegistry(filepath.Join("..", "..", "configs", "packs"))
	if err != nil {
		t.Fatalf("LoadPackRegistry returned error: %v", err)
	}

	pack, err := registry.FindByID(context.Background(), "kubernetes")
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if !pack.HasCapability("collect_evidence") {
		t.Fatalf("kubernetes pack should collect evidence")
	}

	items, err := registry.FindByCapability(context.Background(), "propose_remediation")
	if err != nil {
		t.Fatalf("FindByCapability returned error: %v", err)
	}
	if len(items) != 1 || items[0].ID() != "gitops" {
		t.Fatalf("propose_remediation packs = %v, want gitops", packIDs(items))
	}
}

func TestLoadPolicyRepositoryFromConfig(t *testing.T) {
	repository, err := LoadPolicyRepository(filepath.Join("..", "..", "configs", "policies"))
	if err != nil {
		t.Fatalf("LoadPolicyRepository returned error: %v", err)
	}

	policySet, err := repository.Default(context.Background())
	if err != nil {
		t.Fatalf("Default returned error: %v", err)
	}
	if policySet.ID() != "default-approval" {
		t.Fatalf("default policy id = %s, want default-approval", policySet.ID())
	}

	items, err := repository.List(context.Background(), outbound.PolicyFilter{Environment: "demo-us"})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("policy count = %d, want 1", len(items))
	}
}

func TestPolicyRepositoryFindMissing(t *testing.T) {
	repository := NewPolicyRepository("")
	_, err := repository.FindByID(context.Background(), policydomain.ID("missing"))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestRegistryContracts(t *testing.T) {
	var _ outbound.ServiceCatalog = (*ServiceCatalog)(nil)
	var _ outbound.PackRegistry = (*PackRegistry)(nil)
	var _ outbound.PolicyRepository = (*PolicyRepository)(nil)
}

func TestNewPolicyRepositoryDefaultsToFirstSet(t *testing.T) {
	rule, err := policydomain.NewRule(policydomain.NewRuleParams{
		ID:           "deny-high",
		Name:         "Deny high risk",
		BlockedRisks: []remediation.Risk{remediation.RiskHigh},
		Reason:       "high risk denied",
	})
	if err != nil {
		t.Fatalf("NewRule returned error: %v", err)
	}
	set, err := policydomain.NewSet(policydomain.NewSetParams{ID: "default", Name: "Default", Rules: []policydomain.Rule{rule}})
	if err != nil {
		t.Fatalf("NewSet returned error: %v", err)
	}
	repository := NewPolicyRepository("", set)
	defaultSet, err := repository.Default(context.Background())
	if err != nil {
		t.Fatalf("Default returned error: %v", err)
	}
	if defaultSet.ID() != "default" {
		t.Fatalf("default id = %s, want default", defaultSet.ID())
	}
}

func packIDs(items []*packdomain.Pack) []packdomain.ID {
	result := make([]packdomain.ID, 0, len(items))
	for _, item := range items {
		result = append(result, item.ID())
	}
	return result
}
