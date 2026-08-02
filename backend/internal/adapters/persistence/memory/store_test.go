/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

func TestIncidentRepositorySavesFindsFiltersAndDefensivelyCopies(t *testing.T) {
	store := NewStore()
	repo := store.Incidents()
	item := validIncident(t, "inc-1", incidentdomain.StatusOpen)

	if err := repo.Save(context.Background(), item); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	found, err := repo.FindByID(context.Background(), item.ID())
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if err := found.Close(time.Now().UTC()); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	foundAgain, err := repo.FindByID(context.Background(), item.ID())
	if err != nil {
		t.Fatalf("FindByID second returned error: %v", err)
	}
	if foundAgain.Status() != incidentdomain.StatusOpen {
		t.Fatalf("stored incident mutated through returned pointer")
	}

	listed, err := repo.List(context.Background(), outbound.IncidentFilter{Status: incidentdomain.StatusOpen})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("listed = %d, want 1", len(listed))
	}
}

func TestInvestigationRepositorySavesFindsFiltersAndUpdates(t *testing.T) {
	store := NewStore()
	repo := store.Investigations()
	item := validInvestigation(t, "inv-1", "inc-1")

	if err := repo.Save(context.Background(), item); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	found, err := repo.FindByIncidentID(context.Background(), "inc-1")
	if err != nil {
		t.Fatalf("FindByIncidentID returned error: %v", err)
	}
	if found.ID() != item.ID() {
		t.Fatalf("id = %s, want %s", found.ID(), item.ID())
	}

	if err := found.Start("collect_evidence", time.Now().UTC()); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	if err := repo.Update(context.Background(), found); err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	listed, err := repo.List(context.Background(), outbound.InvestigationFilter{Status: investigationdomain.StatusRunning})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("listed = %d, want 1", len(listed))
	}
}

func TestRepositoryUpdateMissingReturnsNotFound(t *testing.T) {
	store := NewStore()

	if err := store.Incidents().Update(context.Background(), validIncident(t, "inc-1", incidentdomain.StatusOpen)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("incident update err = %v, want ErrNotFound", err)
	}
	if err := store.Investigations().Update(context.Background(), validInvestigation(t, "inv-1", "inc-1")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("investigation update err = %v, want ErrNotFound", err)
	}
}

func TestRemediationRepositorySavesFindsActionAndUpdatesPlan(t *testing.T) {
	store := NewStore()
	repo := store.Remediations()
	plan := validPlan(t)

	if err := repo.Save(context.Background(), "inv-1", []*remediationdomain.Plan{plan}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	ref, err := repo.FindAction(context.Background(), "act-1")
	if err != nil {
		t.Fatalf("FindAction returned error: %v", err)
	}
	if ref.InvestigationID != "inv-1" {
		t.Fatalf("investigation id = %s, want inv-1", ref.InvestigationID)
	}
	action := ref.Action
	if err := action.Approve("operator", time.Now().UTC()); err != nil {
		t.Fatalf("Approve returned error: %v", err)
	}
	if err := ref.Plan.ReplaceAction(action); err != nil {
		t.Fatalf("ReplaceAction returned error: %v", err)
	}
	if err := repo.UpdatePlan(context.Background(), ref.InvestigationID, ref.Plan); err != nil {
		t.Fatalf("UpdatePlan returned error: %v", err)
	}
	updated, err := repo.FindAction(context.Background(), "act-1")
	if err != nil {
		t.Fatalf("FindAction updated returned error: %v", err)
	}
	if updated.Action.ApprovalStatus() != remediationdomain.ApprovalApproved {
		t.Fatalf("approval status = %s, want approved", updated.Action.ApprovalStatus())
	}
}

func validIncident(t *testing.T, id incidentdomain.ID, status incidentdomain.Status) *incidentdomain.Incident {
	t.Helper()
	item, err := incidentdomain.New(incidentdomain.NewIncidentParams{
		ID:          id,
		Title:       "Checkout errors",
		Summary:     "Error rate increased after deployment.",
		Source:      "alertmanager",
		Severity:    incidentdomain.SeveritySEV2,
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		TimeWindow:  "last 30 minutes",
		CreatedAt:   time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("incident New returned error: %v", err)
	}
	if status == incidentdomain.StatusClosed {
		if err := item.Close(time.Now().UTC()); err != nil {
			t.Fatalf("Close returned error: %v", err)
		}
	}
	return item
}

func validInvestigation(t *testing.T, id investigationdomain.ID, incidentID incidentdomain.ID) *investigationdomain.Investigation {
	t.Helper()
	item, err := investigationdomain.New(investigationdomain.NewInvestigationParams{
		ID:          id,
		IncidentID:  incidentID,
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		PackIDs:     []investigationdomain.PackID{"kubernetes"},
		StartedBy:   "operator",
		StartedAt:   time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("investigation New returned error: %v", err)
	}
	return item
}

func validPlan(t *testing.T) *remediationdomain.Plan {
	t.Helper()
	action, err := remediationdomain.NewAction(remediationdomain.NewActionParams{
		ID:            "act-1",
		RemediationID: "rem-1",
		Type:          remediationdomain.ActionTypeGitOpsPatch,
		Target:        "apps/checkout-api/deployment.yaml",
		Payload:       map[string]any{"op": "replace"},
		DryRunResult:  "PASS",
	})
	if err != nil {
		t.Fatalf("NewAction returned error: %v", err)
	}
	plan, err := remediationdomain.NewPlan(remediationdomain.NewPlanParams{
		ID:               "rem-1",
		Title:            "Revert bad config",
		Risk:             remediationdomain.RiskLow,
		BlastRadius:      "checkout-api only",
		Steps:            []string{"Patch manifest"},
		Rollback:         "Revert manifest patch",
		RequiresApproval: true,
		Actions:          []remediationdomain.Action{action},
	})
	if err != nil {
		t.Fatalf("NewPlan returned error: %v", err)
	}
	return plan
}
