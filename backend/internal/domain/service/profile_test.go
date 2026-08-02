package service

import (
	"errors"
	"testing"
)

func TestNewProfileCreatesValidServiceProfile(t *testing.T) {
	profile, err := NewProfile(NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "prod-us",
		Namespace:   "shopstack",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"kubernetes", "observability", "kubernetes"},
		Signals:     map[string]string{"error_rate": "rate(http_requests_total[5m])"},
		Metadata:    map[string]string{"team": "payments"},
	})
	if err != nil {
		t.Fatalf("NewProfile returned error: %v", err)
	}

	if !profile.UsesPack("kubernetes") {
		t.Fatalf("expected profile to use kubernetes pack")
	}
	if len(profile.PackIDs()) != 2 {
		t.Fatalf("pack count = %d, want 2", len(profile.PackIDs()))
	}
}

func TestNewProfileRejectsMissingSelectors(t *testing.T) {
	_, err := NewProfile(NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "prod-us",
		Namespace:   "shopstack",
		PackIDs:     []string{"kubernetes"},
	})
	if !errors.Is(err, ErrInvalidProfile) {
		t.Fatalf("err = %v, want ErrInvalidProfile", err)
	}
}

func TestProfileSnapshotIsDefensive(t *testing.T) {
	profile, err := NewProfile(NewProfileParams{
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

	snapshot := profile.Snapshot()
	snapshot.Selectors["app"] = "mutated"

	if profile.Selectors()["app"] != "checkout-api" {
		t.Fatalf("profile selectors were mutated through snapshot")
	}
}
