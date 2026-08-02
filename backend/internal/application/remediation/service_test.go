package remediation

import (
	"context"
	"errors"
	"testing"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type fakeClock struct{ now time.Time }

func (c fakeClock) Now() time.Time { return c.now }

type fakeIncidentRepository struct {
	items   map[incidentdomain.ID]*incidentdomain.Incident
	updated bool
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
func (r *fakeInvestigationRepository) List(context.Context, outbound.InvestigationFilter) ([]*investigationdomain.Investigation, error) {
	return nil, nil
}
func (r *fakeInvestigationRepository) Update(_ context.Context, item *investigationdomain.Investigation) error {
	r.updated = true
	r.items[item.ID()] = item
	return nil
}

type fakeRemediationRepository struct {
	items   map[investigationdomain.ID][]*remediationdomain.Plan
	updated bool
}

func (r *fakeRemediationRepository) Save(_ context.Context, id investigationdomain.ID, plans []*remediationdomain.Plan) error {
	r.items[id] = plans
	return nil
}
func (r *fakeRemediationRepository) FindByInvestigationID(_ context.Context, id investigationdomain.ID) ([]*remediationdomain.Plan, error) {
	return r.items[id], nil
}
func (r *fakeRemediationRepository) FindAction(_ context.Context, id remediationdomain.ActionID) (outbound.RemediationActionRef, error) {
	for investigationID, plans := range r.items {
		for _, plan := range plans {
			if action, ok := plan.Action(id); ok {
				return outbound.RemediationActionRef{InvestigationID: investigationID, Plan: plan, Action: action}, nil
			}
		}
	}
	return outbound.RemediationActionRef{}, errors.New("action not found")
}
func (r *fakeRemediationRepository) UpdatePlan(_ context.Context, id investigationdomain.ID, plan *remediationdomain.Plan) error {
	r.updated = true
	plans := r.items[id]
	for index, existing := range plans {
		if existing.ID() == plan.ID() {
			plans[index] = plan
			r.items[id] = plans
			return nil
		}
	}
	r.items[id] = append(plans, plan)
	return nil
}

type fakeServiceCatalog struct{ profile *servicedomain.Profile }

func (c fakeServiceCatalog) FindByID(context.Context, servicedomain.ID) (*servicedomain.Profile, error) {
	return c.profile, nil
}
func (c fakeServiceCatalog) List(context.Context, outbound.ServiceFilter) ([]*servicedomain.Profile, error) {
	return []*servicedomain.Profile{c.profile}, nil
}

func (c fakeServiceCatalog) Save(context.Context, *servicedomain.Profile) error {
	return nil
}

type fakePackRegistry struct{ pack *packdomain.Pack }

func (r fakePackRegistry) FindByID(context.Context, packdomain.ID) (*packdomain.Pack, error) {
	return r.pack, nil
}
func (r fakePackRegistry) List(context.Context, outbound.PackFilter) ([]*packdomain.Pack, error) {
	return []*packdomain.Pack{r.pack}, nil
}
func (r fakePackRegistry) FindByCapability(context.Context, packdomain.Capability) ([]*packdomain.Pack, error) {
	return []*packdomain.Pack{r.pack}, nil
}
func (r fakePackRegistry) FindBySymptom(context.Context, string) ([]*packdomain.Pack, error) {
	return []*packdomain.Pack{r.pack}, nil
}

type fakePolicyRepository struct{ set *policydomain.Set }

func (r fakePolicyRepository) Save(context.Context, *policydomain.Set) error { return nil }
func (r fakePolicyRepository) FindByID(context.Context, policydomain.ID) (*policydomain.Set, error) {
	return r.set, nil
}
func (r fakePolicyRepository) Default(context.Context) (*policydomain.Set, error) { return r.set, nil }
func (r fakePolicyRepository) List(context.Context, outbound.PolicyFilter) ([]*policydomain.Set, error) {
	return []*policydomain.Set{r.set}, nil
}

type fakePlanner struct{ plans []*remediationdomain.Plan }

func (p fakePlanner) Plan(context.Context, outbound.RemediationPlanningRequest) ([]*remediationdomain.Plan, error) {
	return p.plans, nil
}

type fakeEvaluator struct{ decision policydomain.Decision }

func (e fakeEvaluator) Evaluate(context.Context, outbound.PolicyEvaluationRequest) (policydomain.Evaluation, error) {
	return policydomain.Evaluation{Decision: e.decision, Reason: "test policy"}, nil
}

type fakeExecutor struct{}

func (fakeExecutor) DryRun(context.Context, outbound.ActionExecutionRequest) (outbound.ActionExecutionResult, error) {
	return outbound.ActionExecutionResult{ActionID: "act-1", Status: remediationdomain.ApprovalPending, Message: "dry run passed", ExternalID: "dry-1"}, nil
}
func (fakeExecutor) Execute(context.Context, outbound.ActionExecutionRequest) (outbound.ActionExecutionResult, error) {
	return outbound.ActionExecutionResult{ActionID: "act-1", Status: remediationdomain.ApprovalExecuted, Message: "executed", ExternalID: "exec-1"}, nil
}

func TestNewServiceRequiresDependencies(t *testing.T) {
	_, err := NewService(Dependencies{})
	if !errors.Is(err, ErrMissingDependency) {
		t.Fatalf("err = %v, want ErrMissingDependency", err)
	}
}

func TestProposeRemediationPersistsPlans(t *testing.T) {
	fixture := newFixture(t, policydomain.DecisionRequireApproval)

	plans, err := fixture.service.ProposeRemediation(context.Background(), inbound.ProposeRemediationCommand{
		InvestigationID: fixture.investigation.ID(),
		Actor:           "operator",
	})
	if err != nil {
		t.Fatalf("ProposeRemediation returned error: %v", err)
	}
	if len(plans) != 1 {
		t.Fatalf("plans = %d, want 1", len(plans))
	}
	if len(fixture.remediations.items[fixture.investigation.ID()]) != 1 {
		t.Fatalf("plans were not persisted")
	}
}

func TestExecuteActionRequiresApprovalWhenPolicyRequiresApproval(t *testing.T) {
	fixture := newFixture(t, policydomain.DecisionRequireApproval)
	savePlanForTest(t, fixture)

	_, err := fixture.service.ExecuteAction(context.Background(), inbound.ExecuteActionCommand{
		ActionID: "act-1",
		Actor:    "operator",
	})
	if !errors.Is(err, ErrApprovalRequired) {
		t.Fatalf("err = %v, want ErrApprovalRequired", err)
	}
}

func TestExecuteActionDeniesBlockedPolicy(t *testing.T) {
	fixture := newFixture(t, policydomain.DecisionDeny)
	savePlanForTest(t, fixture)

	_, err := fixture.service.ExecuteAction(context.Background(), inbound.ExecuteActionCommand{
		ActionID: "act-1",
		Actor:    "operator",
	})
	if !errors.Is(err, ErrPolicyDenied) {
		t.Fatalf("err = %v, want ErrPolicyDenied", err)
	}
}

func TestApproveAndExecuteAction(t *testing.T) {
	fixture := newFixture(t, policydomain.DecisionRequireApproval)
	savePlanForTest(t, fixture)

	action, err := fixture.service.ApproveAction(context.Background(), inbound.ApproveActionCommand{
		ActionID: "act-1",
		Actor:    "operator",
	})
	if err != nil {
		t.Fatalf("ApproveAction returned error: %v", err)
	}
	if action.ApprovalStatus() != remediationdomain.ApprovalApproved {
		t.Fatalf("status = %s, want approved", action.ApprovalStatus())
	}

	result, err := fixture.service.ExecuteAction(context.Background(), inbound.ExecuteActionCommand{
		ActionID: "act-1",
		Actor:    "operator",
	})
	if err != nil {
		t.Fatalf("ExecuteAction returned error: %v", err)
	}
	if result.Status != remediationdomain.ApprovalExecuted {
		t.Fatalf("result status = %s, want executed", result.Status)
	}
	if fixture.investigation.Status() != investigationdomain.StatusCompleted {
		t.Fatalf("investigation status = %s, want completed", fixture.investigation.Status())
	}
	if fixture.incident.Status() != incidentdomain.StatusResolved {
		t.Fatalf("incident status = %s, want resolved", fixture.incident.Status())
	}
}

func TestPolicyAllowedActionAutoApprovesAndExecutes(t *testing.T) {
	fixture := newFixture(t, policydomain.DecisionAllow)
	savePlanForTest(t, fixture)

	result, err := fixture.service.ExecuteAction(context.Background(), inbound.ExecuteActionCommand{
		ActionID: "act-1",
		Actor:    "operator",
	})
	if err != nil {
		t.Fatalf("ExecuteAction returned error: %v", err)
	}
	if result.Status != remediationdomain.ApprovalExecuted {
		t.Fatalf("result status = %s, want executed", result.Status)
	}
}

type fixture struct {
	service       *Service
	incident      *incidentdomain.Incident
	investigation *investigationdomain.Investigation
	remediations  *fakeRemediationRepository
}

func newFixture(t *testing.T, decision policydomain.Decision) fixture {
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
	if err := incidentItem.StartInvestigation(now); err != nil {
		t.Fatalf("incident StartInvestigation returned error: %v", err)
	}
	if err := incidentItem.AwaitApproval(now); err != nil {
		t.Fatalf("incident AwaitApproval returned error: %v", err)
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
	if err := investigationItem.Start("collect_evidence", now); err != nil {
		t.Fatalf("investigation Start returned error: %v", err)
	}
	if err := investigationItem.AwaitApproval(now); err != nil {
		t.Fatalf("investigation AwaitApproval returned error: %v", err)
	}
	profile, err := servicedomain.NewProfile(servicedomain.NewProfileParams{
		ID:          "checkout-api",
		Name:        "Checkout API",
		Environment: "prod-us",
		Namespace:   "shopstack",
		Selectors:   map[string]string{"app": "checkout-api"},
		PackIDs:     []string{"kubernetes"},
	})
	if err != nil {
		t.Fatalf("profile New returned error: %v", err)
	}
	pack, err := packdomain.New(packdomain.NewPackParams{
		ID:           "kubernetes",
		Name:         "Kubernetes",
		Version:      "1.0.0",
		Symptoms:     []string{"pod_not_ready"},
		Capabilities: []packdomain.Capability{"collect_evidence"},
		Workflow:     []packdomain.Step{"collect_kubernetes_state"},
	})
	if err != nil {
		t.Fatalf("pack New returned error: %v", err)
	}
	policySet, err := policydomain.NewSet(policydomain.NewSetParams{ID: "default", Name: "Default policy"})
	if err != nil {
		t.Fatalf("policy NewSet returned error: %v", err)
	}
	plan := validPlan(t)
	incidents := &fakeIncidentRepository{items: map[incidentdomain.ID]*incidentdomain.Incident{incidentItem.ID(): incidentItem}}
	investigations := &fakeInvestigationRepository{items: map[investigationdomain.ID]*investigationdomain.Investigation{investigationItem.ID(): investigationItem}}
	remediations := &fakeRemediationRepository{items: map[investigationdomain.ID][]*remediationdomain.Plan{}}
	service, err := NewService(Dependencies{
		Incidents:      incidents,
		Investigations: investigations,
		Remediations:   remediations,
		Services:       fakeServiceCatalog{profile: profile},
		Packs:          fakePackRegistry{pack: pack},
		Policies:       fakePolicyRepository{set: policySet},
		Planner:        fakePlanner{plans: []*remediationdomain.Plan{plan}},
		Evaluator:      fakeEvaluator{decision: decision},
		Executor:       fakeExecutor{},
		Clock:          fakeClock{now: now},
	})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}
	return fixture{service: service, incident: incidentItem, investigation: investigationItem, remediations: remediations}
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

func savePlanForTest(t *testing.T, fixture fixture) {
	t.Helper()
	if err := fixture.remediations.Save(context.Background(), fixture.investigation.ID(), []*remediationdomain.Plan{validPlan(t)}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
}
