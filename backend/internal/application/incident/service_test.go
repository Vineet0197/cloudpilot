package incident

import (
	"context"
	"errors"
	"testing"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type fakeClock struct {
	now time.Time
}

func (c fakeClock) Now() time.Time {
	return c.now
}

type fakeIDs struct{}

func (fakeIDs) NewID(prefix string) string {
	return prefix + "-generated"
}

type fakeIncidentRepository struct {
	items   map[incidentdomain.ID]*incidentdomain.Incident
	updated bool
}

func newFakeIncidentRepository() *fakeIncidentRepository {
	return &fakeIncidentRepository{items: map[incidentdomain.ID]*incidentdomain.Incident{}}
}

func (r *fakeIncidentRepository) Save(_ context.Context, incident *incidentdomain.Incident) error {
	r.items[incident.ID()] = incident
	return nil
}

func (r *fakeIncidentRepository) FindByID(_ context.Context, id incidentdomain.ID) (*incidentdomain.Incident, error) {
	found, ok := r.items[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return found, nil
}

func (r *fakeIncidentRepository) List(_ context.Context, filter outbound.IncidentFilter) ([]*incidentdomain.Incident, error) {
	result := []*incidentdomain.Incident{}
	for _, item := range r.items {
		if filter.Status != "" && item.Status() != filter.Status {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *fakeIncidentRepository) Update(_ context.Context, incident *incidentdomain.Incident) error {
	r.updated = true
	r.items[incident.ID()] = incident
	return nil
}

func TestNewServiceRequiresRepository(t *testing.T) {
	_, err := NewService(Dependencies{})
	if !errors.Is(err, ErrMissingDependency) {
		t.Fatalf("err = %v, want ErrMissingDependency", err)
	}
}

func TestCreateIncidentGeneratesIDAndPersists(t *testing.T) {
	repo := newFakeIncidentRepository()
	now := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)
	service := newServiceForTest(t, repo, now)

	created, err := service.CreateIncident(context.Background(), inbound.CreateIncidentCommand{
		Title:       "Checkout errors",
		Summary:     "Error rate increased after deployment.",
		Source:      "alertmanager",
		Severity:    incidentdomain.SeveritySEV2,
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		TimeWindow:  "last 30 minutes",
	})
	if err != nil {
		t.Fatalf("CreateIncident returned error: %v", err)
	}
	if created.ID() != "inc-generated" {
		t.Fatalf("id = %s, want inc-generated", created.ID())
	}
	if created.CreatedAt() != now {
		t.Fatalf("created at = %s, want %s", created.CreatedAt(), now)
	}
	if _, ok := repo.items[created.ID()]; !ok {
		t.Fatalf("incident was not persisted")
	}
}

func TestUpdateIncidentSeverityPersistsChange(t *testing.T) {
	repo := newFakeIncidentRepository()
	service := newServiceForTest(t, repo, time.Now().UTC())
	created := createIncidentForTest(t, service)

	updated, err := service.UpdateIncidentSeverity(context.Background(), inbound.UpdateIncidentSeverityCommand{
		ID:       created.ID(),
		Severity: incidentdomain.SeveritySEV1,
		Actor:    "operator",
	})
	if err != nil {
		t.Fatalf("UpdateIncidentSeverity returned error: %v", err)
	}
	if updated.Severity() != incidentdomain.SeveritySEV1 {
		t.Fatalf("severity = %s, want %s", updated.Severity(), incidentdomain.SeveritySEV1)
	}
	if !repo.updated {
		t.Fatalf("repository Update was not called")
	}
}

func TestCloseIncidentRequiresActor(t *testing.T) {
	repo := newFakeIncidentRepository()
	service := newServiceForTest(t, repo, time.Now().UTC())
	created := createIncidentForTest(t, service)

	_, err := service.CloseIncident(context.Background(), inbound.CloseIncidentCommand{
		ID:     created.ID(),
		Reason: "resolved externally",
	})
	if !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("err = %v, want ErrInvalidCommand", err)
	}
}

func TestCloseAndReopenIncident(t *testing.T) {
	repo := newFakeIncidentRepository()
	service := newServiceForTest(t, repo, time.Now().UTC())
	created := createIncidentForTest(t, service)

	closed, err := service.CloseIncident(context.Background(), inbound.CloseIncidentCommand{
		ID:     created.ID(),
		Actor:  "operator",
		Reason: "resolved externally",
	})
	if err != nil {
		t.Fatalf("CloseIncident returned error: %v", err)
	}
	if closed.Status() != incidentdomain.StatusClosed {
		t.Fatalf("status = %s, want %s", closed.Status(), incidentdomain.StatusClosed)
	}

	_, err = service.ReopenIncident(context.Background(), inbound.ReopenIncidentCommand{
		ID:     created.ID(),
		Actor:  "operator",
		Reason: "regression returned",
	})
	if !errors.Is(err, incidentdomain.ErrInvalidTransition) {
		t.Fatalf("err = %v, want ErrInvalidTransition", err)
	}
}

func newServiceForTest(t *testing.T, repo outbound.IncidentRepository, now time.Time) *Service {
	t.Helper()
	service, err := NewService(Dependencies{
		Repository: repo,
		Clock:      fakeClock{now: now},
		IDs:        fakeIDs{},
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}
	return service
}

func createIncidentForTest(t *testing.T, service *Service) *incidentdomain.Incident {
	t.Helper()
	created, err := service.CreateIncident(context.Background(), inbound.CreateIncidentCommand{
		Title:       "Checkout errors",
		Summary:     "Error rate increased after deployment.",
		Source:      "alertmanager",
		Severity:    incidentdomain.SeveritySEV2,
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		TimeWindow:  "last 30 minutes",
	})
	if err != nil {
		t.Fatalf("CreateIncident returned error: %v", err)
	}
	return created
}
