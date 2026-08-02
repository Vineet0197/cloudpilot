package incident

import (
	"errors"
	"testing"
	"time"
)

func TestNewCreatesOpenIncident(t *testing.T) {
	now := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)

	created, err := New(NewIncidentParams{
		ID:          "inc-1",
		Title:       "Checkout errors",
		Summary:     "Error rate increased after deployment.",
		Source:      "alertmanager",
		Severity:    SeveritySEV2,
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		TimeWindow:  "last 30 minutes",
		CreatedAt:   now,
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if created.Status() != StatusOpen {
		t.Fatalf("status = %s, want %s", created.Status(), StatusOpen)
	}
	if created.CreatedAt() != now || created.UpdatedAt() != now {
		t.Fatalf("timestamps were not initialized from CreatedAt")
	}
}

func TestNewRejectsInvalidSeverity(t *testing.T) {
	_, err := New(NewIncidentParams{
		ID:          "inc-1",
		Title:       "Checkout errors",
		Summary:     "Error rate increased after deployment.",
		Source:      "alertmanager",
		Severity:    "P0",
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		TimeWindow:  "last 30 minutes",
	})

	if !errors.Is(err, ErrInvalidIncident) {
		t.Fatalf("err = %v, want ErrInvalidIncident", err)
	}
}

func TestStatusTransitions(t *testing.T) {
	created := validIncident(t)

	if err := created.StartInvestigation(time.Time{}); err != nil {
		t.Fatalf("StartInvestigation returned error: %v", err)
	}
	if err := created.AwaitApproval(time.Time{}); err != nil {
		t.Fatalf("AwaitApproval returned error: %v", err)
	}
	if err := created.Resolve(time.Time{}); err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if err := created.Reopen(time.Time{}); err != nil {
		t.Fatalf("Reopen returned error: %v", err)
	}
}

func TestClosedIncidentCannotReopen(t *testing.T) {
	created := validIncident(t)
	if err := created.Close(time.Time{}); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	err := created.Reopen(time.Time{})
	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("err = %v, want ErrInvalidTransition", err)
	}
}

func TestRehydrateValidatesSnapshot(t *testing.T) {
	_, err := Rehydrate(Snapshot{
		ID:          "inc-1",
		Title:       "Checkout errors",
		Summary:     "Error rate increased after deployment.",
		Source:      "alertmanager",
		Severity:    SeveritySEV2,
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		TimeWindow:  "last 30 minutes",
		Status:      StatusResolved,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Rehydrate returned error: %v", err)
	}
}

func validIncident(t *testing.T) *Incident {
	t.Helper()
	created, err := New(NewIncidentParams{
		ID:          "inc-1",
		Title:       "Checkout errors",
		Summary:     "Error rate increased after deployment.",
		Source:      "alertmanager",
		Severity:    SeveritySEV2,
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		TimeWindow:  "last 30 minutes",
	})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	return created
}
