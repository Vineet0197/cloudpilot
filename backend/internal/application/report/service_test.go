package report

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type fakeIncidentRepository struct {
	items map[incidentdomain.ID]*incidentdomain.Incident
}

func (r fakeIncidentRepository) Save(context.Context, *incidentdomain.Incident) error { return nil }
func (r fakeIncidentRepository) FindByID(_ context.Context, id incidentdomain.ID) (*incidentdomain.Incident, error) {
	item, ok := r.items[id]
	if !ok {
		return nil, errors.New("incident not found")
	}
	return item, nil
}
func (r fakeIncidentRepository) List(context.Context, outbound.IncidentFilter) ([]*incidentdomain.Incident, error) {
	return nil, nil
}
func (r fakeIncidentRepository) Update(context.Context, *incidentdomain.Incident) error { return nil }

type fakeInvestigationRepository struct {
	items map[investigationdomain.ID]*investigationdomain.Investigation
}

func (r fakeInvestigationRepository) Save(context.Context, *investigationdomain.Investigation) error {
	return nil
}
func (r fakeInvestigationRepository) FindByID(_ context.Context, id investigationdomain.ID) (*investigationdomain.Investigation, error) {
	item, ok := r.items[id]
	if !ok {
		return nil, errors.New("investigation not found")
	}
	return item, nil
}
func (r fakeInvestigationRepository) FindByIncidentID(_ context.Context, id incidentdomain.ID) (*investigationdomain.Investigation, error) {
	for _, item := range r.items {
		if item.IncidentID() == id {
			return item, nil
		}
	}
	return nil, errors.New("investigation not found")
}
func (r fakeInvestigationRepository) List(context.Context, outbound.InvestigationFilter) ([]*investigationdomain.Investigation, error) {
	return nil, nil
}
func (r fakeInvestigationRepository) Update(context.Context, *investigationdomain.Investigation) error {
	return nil
}

type fakeRemediationRepository struct {
	items map[investigationdomain.ID][]*remediationdomain.Plan
}

func (r fakeRemediationRepository) Save(context.Context, investigationdomain.ID, []*remediationdomain.Plan) error {
	return nil
}
func (r fakeRemediationRepository) FindByInvestigationID(_ context.Context, id investigationdomain.ID) ([]*remediationdomain.Plan, error) {
	return r.items[id], nil
}
func (r fakeRemediationRepository) FindAction(context.Context, remediationdomain.ActionID) (outbound.RemediationActionRef, error) {
	return outbound.RemediationActionRef{}, nil
}
func (r fakeRemediationRepository) UpdatePlan(context.Context, investigationdomain.ID, *remediationdomain.Plan) error {
	return nil
}

func TestNewServiceRequiresDependencies(t *testing.T) {
	_, err := NewService(Dependencies{})
	if !errors.Is(err, ErrMissingDependency) {
		t.Fatalf("err = %v, want ErrMissingDependency", err)
	}
}

func TestBuildIncidentReportDefaultsToMarkdown(t *testing.T) {
	service, incidentItem, investigationItem := newFixture(t)

	report, err := service.BuildIncidentReport(context.Background(), inbound.BuildIncidentReportQuery{
		IncidentID: incidentItem.ID(),
		Actor:      "operator",
	})
	if err != nil {
		t.Fatalf("BuildIncidentReport returned error: %v", err)
	}
	if report.Format != inbound.ReportFormatMarkdown {
		t.Fatalf("format = %s, want markdown", report.Format)
	}
	if report.InvestigationID != investigationItem.ID() {
		t.Fatalf("investigation id = %s, want %s", report.InvestigationID, investigationItem.ID())
	}
	if !strings.Contains(report.Content, "CloudPilot Incident Report") {
		t.Fatalf("markdown report did not contain title")
	}
	if report.ContentType != "text/markdown; charset=utf-8" {
		t.Fatalf("content type = %s", report.ContentType)
	}
}

func TestBuildIncidentReportJSON(t *testing.T) {
	service, _, investigationItem := newFixture(t)

	report, err := service.BuildIncidentReport(context.Background(), inbound.BuildIncidentReportQuery{
		InvestigationID: investigationItem.ID(),
		Format:          inbound.ReportFormatJSON,
		Actor:           "operator",
	})
	if err != nil {
		t.Fatalf("BuildIncidentReport returned error: %v", err)
	}
	if report.ContentType != "application/json" {
		t.Fatalf("content type = %s, want application/json", report.ContentType)
	}
	if !strings.Contains(report.Content, `"incident"`) {
		t.Fatalf("json report did not contain incident key")
	}
}

func TestBuildIncidentReportRequiresActor(t *testing.T) {
	service, incidentItem, _ := newFixture(t)

	_, err := service.BuildIncidentReport(context.Background(), inbound.BuildIncidentReportQuery{
		IncidentID: incidentItem.ID(),
	})
	if !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("err = %v, want ErrInvalidQuery", err)
	}
}

func TestBuildIncidentReportRejectsUnsupportedFormat(t *testing.T) {
	service, incidentItem, _ := newFixture(t)

	_, err := service.BuildIncidentReport(context.Background(), inbound.BuildIncidentReportQuery{
		IncidentID: incidentItem.ID(),
		Format:     "pdf",
		Actor:      "operator",
	})
	if !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("err = %v, want ErrInvalidQuery", err)
	}
}

func newFixture(t *testing.T) (*Service, *incidentdomain.Incident, *investigationdomain.Investigation) {
	t.Helper()
	now := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)
	incidentItem, err := incidentdomain.New(incidentdomain.NewIncidentParams{
		ID:          "inc-1",
		Title:       "Checkout errors",
		Summary:     "Error rate increased after deployment.",
		Source:      "alertmanager",
		Severity:    incidentdomain.SeveritySEV2,
		ServiceID:   "checkout-api",
		Environment: "prod-us",
		TimeWindow:  "last 30 minutes",
		CreatedAt:   now,
	})
	if err != nil {
		t.Fatalf("incident New returned error: %v", err)
	}
	investigationItem, err := investigationdomain.New(investigationdomain.NewInvestigationParams{
		ID:          "inv-1",
		IncidentID:  incidentItem.ID(),
		ServiceID:   incidentItem.ServiceID(),
		Environment: incidentItem.Environment(),
		PackIDs:     []investigationdomain.PackID{"kubernetes"},
		StartedBy:   "operator",
		StartedAt:   now,
	})
	if err != nil {
		t.Fatalf("investigation New returned error: %v", err)
	}
	evidence, err := investigationdomain.NewEvidence(investigationdomain.NewEvidenceParams{
		ID:         "ev-1",
		Source:     "Kubernetes",
		Summary:    "Pods are restarting.",
		Severity:   investigationdomain.SeverityWarning,
		Confidence: 0.8,
	})
	if err != nil {
		t.Fatalf("evidence New returned error: %v", err)
	}
	if err := investigationItem.AddEvidence(evidence); err != nil {
		t.Fatalf("AddEvidence returned error: %v", err)
	}
	action, err := remediationdomain.NewAction(remediationdomain.NewActionParams{
		ID:            "act-1",
		RemediationID: "rem-1",
		Type:          remediationdomain.ActionTypeGitOpsPatch,
		Target:        "apps/checkout-api/deployment.yaml",
		Payload:       map[string]any{"op": "replace"},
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
	service, err := NewService(Dependencies{
		Incidents:      fakeIncidentRepository{items: map[incidentdomain.ID]*incidentdomain.Incident{incidentItem.ID(): incidentItem}},
		Investigations: fakeInvestigationRepository{items: map[investigationdomain.ID]*investigationdomain.Investigation{investigationItem.ID(): investigationItem}},
		Remediations:   fakeRemediationRepository{items: map[investigationdomain.ID][]*remediationdomain.Plan{investigationItem.ID(): []*remediationdomain.Plan{plan}}},
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}
	return service, incidentItem, investigationItem
}
