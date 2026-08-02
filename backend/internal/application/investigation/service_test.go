package investigation

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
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

func (r *fakeIncidentRepository) Save(_ context.Context, item *incidentdomain.Incident) error {
	r.items[item.ID()] = item
	return nil
}

func (r *fakeIncidentRepository) FindByID(_ context.Context, id incidentdomain.ID) (*incidentdomain.Incident, error) {
	item, ok := r.items[id]
	if !ok {
		return nil, errors.New("incident not found")
	}
	return item, nil
}

func (r *fakeIncidentRepository) List(context.Context, outbound.IncidentFilter) ([]*incidentdomain.Incident, error) {
	return nil, nil
}

func (r *fakeIncidentRepository) Update(_ context.Context, item *incidentdomain.Incident) error {
	r.updated = true
	r.items[item.ID()] = item
	return nil
}

type fakeInvestigationRepository struct {
	items   map[investigationdomain.ID]*investigationdomain.Investigation
	updated bool
}

func newFakeInvestigationRepository() *fakeInvestigationRepository {
	return &fakeInvestigationRepository{items: map[investigationdomain.ID]*investigationdomain.Investigation{}}
}

func (r *fakeInvestigationRepository) Save(_ context.Context, item *investigationdomain.Investigation) error {
	r.items[item.ID()] = item
	return nil
}

func (r *fakeInvestigationRepository) FindByID(_ context.Context, id investigationdomain.ID) (*investigationdomain.Investigation, error) {
	item, ok := r.items[id]
	if !ok {
		return nil, errors.New("investigation not found")
	}
	return item, nil
}

func (r *fakeInvestigationRepository) FindByIncidentID(_ context.Context, id incidentdomain.ID) (*investigationdomain.Investigation, error) {
	for _, item := range r.items {
		if item.IncidentID() == id {
			return item, nil
		}
	}
	return nil, errors.New("investigation not found")
}

func (r *fakeInvestigationRepository) List(_ context.Context, filter outbound.InvestigationFilter) ([]*investigationdomain.Investigation, error) {
	result := []*investigationdomain.Investigation{}
	for _, item := range r.items {
		if filter.Status != "" && item.Status() != filter.Status {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *fakeInvestigationRepository) Update(_ context.Context, item *investigationdomain.Investigation) error {
	r.updated = true
	r.items[item.ID()] = item
	return nil
}

type fakeServiceCatalog struct {
	profile *servicedomain.Profile
}

func (c fakeServiceCatalog) FindByID(context.Context, servicedomain.ID) (*servicedomain.Profile, error) {
	return c.profile, nil
}

func (c fakeServiceCatalog) List(context.Context, outbound.ServiceFilter) ([]*servicedomain.Profile, error) {
	return []*servicedomain.Profile{c.profile}, nil
}

func (c fakeServiceCatalog) Save(context.Context, *servicedomain.Profile) error {
	return nil
}

type fakePackRegistry struct {
	packs map[packdomain.ID]*packdomain.Pack
}

func (r fakePackRegistry) FindByID(_ context.Context, id packdomain.ID) (*packdomain.Pack, error) {
	pack, ok := r.packs[id]
	if !ok {
		return nil, errors.New("pack not found")
	}
	return pack, nil
}

func (r fakePackRegistry) List(context.Context, outbound.PackFilter) ([]*packdomain.Pack, error) {
	return nil, nil
}

func (r fakePackRegistry) FindByCapability(context.Context, packdomain.Capability) ([]*packdomain.Pack, error) {
	return nil, nil
}

func (r fakePackRegistry) FindBySymptom(context.Context, string) ([]*packdomain.Pack, error) {
	return nil, nil
}

type fakeEvidenceCollector struct {
	evidence []investigationdomain.Evidence
	err      error
}

func (c fakeEvidenceCollector) Name() string {
	return "fake"
}

func (c fakeEvidenceCollector) Supports(context.Context, outbound.EvidenceCollectionRequest) bool {
	return true
}

func (c fakeEvidenceCollector) Collect(context.Context, outbound.EvidenceCollectionRequest) ([]investigationdomain.Evidence, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.evidence, nil
}

type fakeRanker struct {
	hypotheses []investigationdomain.Hypothesis
}

func (r fakeRanker) Rank(context.Context, outbound.HypothesisRankingRequest) ([]investigationdomain.Hypothesis, error) {
	return r.hypotheses, nil
}

func TestNewServiceRequiresDependencies(t *testing.T) {
	_, err := NewService(Dependencies{})
	if !errors.Is(err, ErrMissingDependency) {
		t.Fatalf("err = %v, want ErrMissingDependency", err)
	}
}

func TestStartInvestigationCreatesRunningInvestigation(t *testing.T) {
	fixture := newFixture(t)

	created, err := fixture.service.StartInvestigation(context.Background(), inbound.StartInvestigationCommand{
		IncidentID: fixture.incident.ID(),
		StartedBy:  "operator",
	})
	if err != nil {
		t.Fatalf("StartInvestigation returned error: %v", err)
	}

	if created.Status() != investigationdomain.StatusRunning {
		t.Fatalf("status = %s, want %s", created.Status(), investigationdomain.StatusRunning)
	}
	if created.ID() != "inv-generated" {
		t.Fatalf("id = %s, want inv-generated", created.ID())
	}
	if fixture.incidents.items[fixture.incident.ID()].Status() != incidentdomain.StatusInvestigating {
		t.Fatalf("incident status was not moved to investigating")
	}
}

func TestCollectEvidenceUpdatesInvestigation(t *testing.T) {
	fixture := newFixture(t)
	created := startInvestigationForTest(t, fixture)

	updated, err := fixture.service.CollectEvidence(context.Background(), inbound.CollectEvidenceCommand{
		InvestigationID: created.ID(),
		Actor:           "operator",
	})
	if err != nil {
		t.Fatalf("CollectEvidence returned error: %v", err)
	}

	if len(updated.Evidence()) != 1 {
		t.Fatalf("evidence count = %d, want 1", len(updated.Evidence()))
	}
	if !fixture.investigations.updated {
		t.Fatalf("investigation repository Update was not called")
	}
}

func TestCollectEvidenceRecordsCollectorFailureAsEvidence(t *testing.T) {
	fixture := newFixture(t)
	fixture.service.collectors = []outbound.EvidenceCollector{
		fakeEvidenceCollector{err: errors.New("kubectl get pods failed: forbidden")},
	}
	created := startInvestigationForTest(t, fixture)

	updated, err := fixture.service.CollectEvidence(context.Background(), inbound.CollectEvidenceCommand{
		InvestigationID: created.ID(),
		Actor:           "operator",
	})
	if err != nil {
		t.Fatalf("CollectEvidence returned error: %v", err)
	}

	evidence := updated.Evidence()
	if len(evidence) != 1 {
		t.Fatalf("evidence count = %d, want 1", len(evidence))
	}
	if evidence[0].Severity() != investigationdomain.SeverityCritical {
		t.Fatalf("evidence severity = %s, want %s", evidence[0].Severity(), investigationdomain.SeverityCritical)
	}
	if !strings.Contains(evidence[0].Summary(), "kubectl get pods failed") {
		t.Fatalf("evidence summary = %q, want kubectl failure detail", evidence[0].Summary())
	}
	if updated.CurrentStep() != "rank_hypotheses" {
		t.Fatalf("current step = %s, want rank_hypotheses", updated.CurrentStep())
	}
	if !fixture.investigations.updated {
		t.Fatalf("investigation repository Update was not called")
	}
}

func TestRankHypothesesMovesInvestigationToAwaitingApproval(t *testing.T) {
	fixture := newFixture(t)
	created := startInvestigationForTest(t, fixture)
	_, err := fixture.service.CollectEvidence(context.Background(), inbound.CollectEvidenceCommand{
		InvestigationID: created.ID(),
		Actor:           "operator",
	})
	if err != nil {
		t.Fatalf("CollectEvidence returned error: %v", err)
	}

	updated, err := fixture.service.RankHypotheses(context.Background(), inbound.RankHypothesesCommand{
		InvestigationID: created.ID(),
		Actor:           "operator",
	})
	if err != nil {
		t.Fatalf("RankHypotheses returned error: %v", err)
	}

	if updated.Status() != investigationdomain.StatusAwaitingApproval {
		t.Fatalf("status = %s, want %s", updated.Status(), investigationdomain.StatusAwaitingApproval)
	}
	if len(updated.Hypotheses()) != 1 {
		t.Fatalf("hypothesis count = %d, want 1", len(updated.Hypotheses()))
	}
	if fixture.incidents.items[fixture.incident.ID()].Status() != incidentdomain.StatusAwaitingApproval {
		t.Fatalf("incident status was not moved to awaiting approval")
	}
}

func TestCollectEvidenceRequiresActor(t *testing.T) {
	fixture := newFixture(t)
	created := startInvestigationForTest(t, fixture)

	_, err := fixture.service.CollectEvidence(context.Background(), inbound.CollectEvidenceCommand{
		InvestigationID: created.ID(),
	})
	if !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("err = %v, want ErrInvalidCommand", err)
	}
}

type fixture struct {
	service        *Service
	incidents      *fakeIncidentRepository
	investigations *fakeInvestigationRepository
	incident       *incidentdomain.Incident
}

func newFixture(t *testing.T) fixture {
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
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "prod-us",
		Namespace:   "shopstack",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"kubernetes"},
		Signals:     map[string]string{"error_rate": "rate(http_requests_total[5m])"},
	})
	if err != nil {
		t.Fatalf("service profile New returned error: %v", err)
	}
	pack, err := packdomain.New(packdomain.NewPackParams{
		ID:           "kubernetes",
		Name:         "Kubernetes",
		Version:      "1.0.0",
		Symptoms:     []string{"pod_not_ready"},
		Capabilities: []packdomain.Capability{"collect_evidence"},
		Workflow:     []packdomain.Step{"collect_kubernetes_state"},
		PublicSafe:   true,
	})
	if err != nil {
		t.Fatalf("pack New returned error: %v", err)
	}
	evidence, err := investigationdomain.NewEvidence(investigationdomain.NewEvidenceParams{
		ID:         "ev-1",
		Source:     "Kubernetes",
		Query:      "list pods",
		Summary:    "Pods are restarting.",
		Severity:   investigationdomain.SeverityWarning,
		Confidence: 0.8,
	})
	if err != nil {
		t.Fatalf("evidence New returned error: %v", err)
	}
	hypothesis, err := investigationdomain.NewHypothesis(investigationdomain.NewHypothesisParams{
		ID:                    "hyp-1",
		Statement:             "Recent rollout caused pod restarts.",
		Confidence:            0.9,
		SupportingEvidenceIDs: []investigationdomain.EvidenceID{"ev-1"},
	})
	if err != nil {
		t.Fatalf("hypothesis New returned error: %v", err)
	}
	incidents := newFakeIncidentRepository()
	incidents.items[incidentItem.ID()] = incidentItem
	investigations := newFakeInvestigationRepository()
	service, err := NewService(Dependencies{
		Incidents:      incidents,
		Investigations: investigations,
		Services:       fakeServiceCatalog{profile: profile},
		Packs:          fakePackRegistry{packs: map[packdomain.ID]*packdomain.Pack{"kubernetes": pack}},
		Collectors:     []outbound.EvidenceCollector{fakeEvidenceCollector{evidence: []investigationdomain.Evidence{evidence}}},
		Ranker:         fakeRanker{hypotheses: []investigationdomain.Hypothesis{hypothesis}},
		Clock:          fakeClock{now: now},
		IDs:            fakeIDs{},
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}
	return fixture{service: service, incidents: incidents, investigations: investigations, incident: incidentItem}
}

func startInvestigationForTest(t *testing.T, fixture fixture) *investigationdomain.Investigation {
	t.Helper()
	created, err := fixture.service.StartInvestigation(context.Background(), inbound.StartInvestigationCommand{
		IncidentID: fixture.incident.ID(),
		StartedBy:  "operator",
	})
	if err != nil {
		t.Fatalf("StartInvestigation returned error: %v", err)
	}
	return created
}
