/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package local

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/adapters/gitops/common"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

func TestReaderReturnsWarningEvidenceForMatchingRecentChanges(t *testing.T) {
	reader := NewReader(ReaderOptions{
		Client: fakeClient{changes: []common.Change{
			{
				CommitHash: "1234567890abcdef",
				Author:     "Alice",
				Subject:    "Update checkout-api deployment",
				ChangedAt:  time.Now().UTC(),
				Files:      []string{"manifests/checkout-api/deployment.yaml"},
			},
			{
				CommitHash: "ignored",
				Author:     "Bob",
				Subject:    "Update unrelated service",
				ChangedAt:  time.Now().UTC(),
				Files:      []string{"manifests/catalog/deployment.yaml"},
			},
		}},
		RepoPath:   "/repo",
		Lookback:   time.Hour,
		MaxCommits: 10,
		PathHints:  []string{"manifests"},
	})

	items, err := reader.RecentChanges(context.Background(), validProfile(t))
	if err != nil {
		t.Fatalf("RecentChanges returned error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(items))
	}
	if items[0].Severity() != "warning" {
		t.Fatalf("severity = %s, want warning", items[0].Severity())
	}
	if !strings.Contains(items[0].Summary(), "checkout-api") {
		t.Fatalf("summary = %q, want checkout-api", items[0].Summary())
	}
}

func TestReaderReturnsInfoEvidenceWhenNoChangesMatch(t *testing.T) {
	reader := NewReader(ReaderOptions{
		Client: fakeClient{changes: []common.Change{
			{
				CommitHash: "ignored",
				Author:     "Bob",
				Subject:    "Update unrelated service",
				ChangedAt:  time.Now().UTC(),
				Files:      []string{"platform/gateway.yaml"},
			},
		}},
		RepoPath: "/repo",
	})

	items, err := reader.RecentChanges(context.Background(), validProfile(t))
	if err != nil {
		t.Fatalf("RecentChanges returned error: %v", err)
	}
	if items[0].Severity() != "info" {
		t.Fatalf("severity = %s, want info", items[0].Severity())
	}
}

type fakeClient struct {
	changes []common.Change
}

func (f fakeClient) RecentChanges(context.Context, common.Query) ([]common.Change, error) {
	return f.changes, nil
}

func validProfile(t *testing.T) *servicedomain.Profile {
	t.Helper()
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "demo-us",
		Namespace:   "shopstack",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"gitops"},
		Metadata:    map[string]string{"owner": "public-demo"},
	})
	if err != nil {
		t.Fatalf("NewProfile returned error: %v", err)
	}
	return profile
}
