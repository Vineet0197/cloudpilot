/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package remediation

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	policydomain "github.com/Vineet0197/cloudpilot/internal/domain/policy"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
	"go.uber.org/zap"
)

var (
	ErrMissingDependency = errors.New("missing remediation use case dependency")
	ErrInvalidCommand    = errors.New("invalid remediation command")
	ErrPolicyDenied      = errors.New("remediation action denied by policy")
	ErrApprovalRequired  = errors.New("remediation action requires approval")
)

type Service struct {
	incidents      outbound.IncidentRepository
	investigations outbound.InvestigationRepository
	remediations   outbound.RemediationRepository
	services       outbound.ServiceCatalog
	packs          outbound.PackRegistry
	policies       outbound.PolicyRepository
	planner        outbound.RemediationPlanner
	evaluator      outbound.PolicyEvaluator
	executor       outbound.ActionExecutor
	clock          clock.Clock
	log            logger.Logger
}

var _ inbound.RemediationUseCase = (*Service)(nil)

func NewService(deps Dependencies) (*Service, error) {
	if deps.Incidents == nil {
		return nil, fmt.Errorf("%w: incident repository", ErrMissingDependency)
	}
	if deps.Investigations == nil {
		return nil, fmt.Errorf("%w: investigation repository", ErrMissingDependency)
	}
	if deps.Remediations == nil {
		return nil, fmt.Errorf("%w: remediation repository", ErrMissingDependency)
	}
	if deps.Services == nil {
		return nil, fmt.Errorf("%w: service catalog", ErrMissingDependency)
	}
	if deps.Packs == nil {
		return nil, fmt.Errorf("%w: pack registry", ErrMissingDependency)
	}
	if deps.Policies == nil {
		return nil, fmt.Errorf("%w: policy repository", ErrMissingDependency)
	}
	if deps.Planner == nil {
		return nil, fmt.Errorf("%w: remediation planner", ErrMissingDependency)
	}
	if deps.Evaluator == nil {
		return nil, fmt.Errorf("%w: policy evaluator", ErrMissingDependency)
	}
	if deps.Executor == nil {
		return nil, fmt.Errorf("%w: action executor", ErrMissingDependency)
	}
	if deps.Clock == nil {
		deps.Clock = clock.SystemClock{}
	}
	return &Service{
		incidents:      deps.Incidents,
		investigations: deps.Investigations,
		remediations:   deps.Remediations,
		services:       deps.Services,
		packs:          deps.Packs,
		policies:       deps.Policies,
		planner:        deps.Planner,
		evaluator:      deps.Evaluator,
		executor:       deps.Executor,
		clock:          deps.Clock,
		log:            deps.Logger,
	}, nil
}

func (s *Service) ListRemediations(ctx context.Context, query inbound.ListRemediationsQuery) ([]*remediationdomain.Plan, error) {
	if strings.TrimSpace(string(query.InvestigationID)) == "" {
		return nil, fmt.Errorf("%w: investigation id is required", ErrInvalidCommand)
	}
	plans, err := s.remediations.FindByInvestigationID(ctx, query.InvestigationID)
	if errors.Is(err, sharederrors.ErrNotFound) {
		return []*remediationdomain.Plan{}, nil
	}
	if err != nil {
		s.warn("failed to list remediation plans", zap.String("investigation_id", string(query.InvestigationID)), zap.Error(err))
		return nil, err
	}
	s.info("remediation plans listed", zap.String("investigation_id", string(query.InvestigationID)), zap.Int("plan_count", len(plans)))
	return plans, nil
}

func (s *Service) ProposeRemediation(ctx context.Context, command inbound.ProposeRemediationCommand) ([]*remediationdomain.Plan, error) {
	s.info("remediation proposal requested", zap.String("investigation_id", string(command.InvestigationID)), zap.String("actor", command.Actor))
	if strings.TrimSpace(command.Actor) == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	investigation, incident, profile, packs, err := s.loadContext(ctx, command.InvestigationID)
	if err != nil {
		s.warn("failed to load remediation context", zap.String("investigation_id", string(command.InvestigationID)), zap.Error(err))
		return nil, err
	}
	s.info("loaded remediation context",
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("incident_id", string(incident.ID())),
		zap.String("service_id", string(profile.ID())),
		zap.Int("evidence_count", len(investigation.Evidence())),
		zap.Int("hypothesis_count", len(investigation.Hypotheses())),
		zap.Int("pack_count", len(packs)),
	)
	plans, err := s.planner.Plan(ctx, outbound.RemediationPlanningRequest{
		Incident:      incident,
		Investigation: investigation,
		Service:       profile,
		Packs:         packs,
		Evidence:      investigation.Evidence(),
		Hypotheses:    investigation.Hypotheses(),
	})
	if err != nil {
		s.warn("remediation planner failed", zap.String("investigation_id", string(investigation.ID())), zap.Error(err))
		return nil, err
	}
	if err := s.remediations.Save(ctx, investigation.ID(), plans); err != nil {
		s.warn("failed to persist remediation plans", zap.String("investigation_id", string(investigation.ID())), zap.Error(err))
		return nil, err
	}
	s.info("remediation plans proposed",
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("incident_id", string(incident.ID())),
		zap.Int("plan_count", len(plans)),
	)
	return plans, nil
}

func (s *Service) ApproveAction(ctx context.Context, command inbound.ApproveActionCommand) (remediationdomain.Action, error) {
	s.info("remediation action approval requested", zap.String("action_id", string(command.ActionID)), zap.String("actor", command.Actor))
	if strings.TrimSpace(command.Actor) == "" {
		return remediationdomain.Action{}, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	ref, err := s.remediations.FindAction(ctx, command.ActionID)
	if err != nil {
		s.warn("failed to load remediation action for approval", zap.String("action_id", string(command.ActionID)), zap.Error(err))
		return remediationdomain.Action{}, err
	}
	action := ref.Action
	if err := action.Approve(command.Actor, s.clock.Now()); err != nil {
		return remediationdomain.Action{}, err
	}
	if err := ref.Plan.ReplaceAction(action); err != nil {
		return remediationdomain.Action{}, err
	}
	if err := s.remediations.UpdatePlan(ctx, ref.InvestigationID, ref.Plan); err != nil {
		s.warn("failed to persist approved remediation action", zap.String("action_id", string(command.ActionID)), zap.Error(err))
		return remediationdomain.Action{}, err
	}
	s.info("remediation action approved", zap.String("action_id", string(action.ID())), zap.String("investigation_id", string(ref.InvestigationID)))
	return action, nil
}

func (s *Service) RejectAction(ctx context.Context, command inbound.RejectActionCommand) (remediationdomain.Action, error) {
	s.info("remediation action rejection requested", zap.String("action_id", string(command.ActionID)), zap.String("actor", command.Actor))
	if strings.TrimSpace(command.Actor) == "" {
		return remediationdomain.Action{}, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	ref, err := s.remediations.FindAction(ctx, command.ActionID)
	if err != nil {
		s.warn("failed to load remediation action for rejection", zap.String("action_id", string(command.ActionID)), zap.Error(err))
		return remediationdomain.Action{}, err
	}
	action := ref.Action
	if err := action.Reject(command.Reason); err != nil {
		return remediationdomain.Action{}, err
	}
	if err := ref.Plan.ReplaceAction(action); err != nil {
		return remediationdomain.Action{}, err
	}
	if err := s.remediations.UpdatePlan(ctx, ref.InvestigationID, ref.Plan); err != nil {
		s.warn("failed to persist rejected remediation action", zap.String("action_id", string(command.ActionID)), zap.Error(err))
		return remediationdomain.Action{}, err
	}
	s.info("remediation action rejected", zap.String("action_id", string(action.ID())), zap.String("investigation_id", string(ref.InvestigationID)))
	return action, nil
}

func (s *Service) DryRunAction(ctx context.Context, command inbound.DryRunActionCommand) (inbound.ActionResult, error) {
	s.info("remediation dry run requested", zap.String("action_id", string(command.ActionID)), zap.String("actor", command.Actor))
	if strings.TrimSpace(command.Actor) == "" {
		return inbound.ActionResult{}, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	ref, investigation, _, profile, err := s.loadActionContext(ctx, command.ActionID)
	if err != nil {
		s.warn("failed to load remediation action context for dry run", zap.String("action_id", string(command.ActionID)), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	result, err := s.executor.DryRun(ctx, outbound.ActionExecutionRequest{
		Service: profile,
		Plan:    ref.Plan,
		Action:  ref.Action,
		Actor:   command.Actor,
	})
	if err != nil {
		s.warn("remediation dry run failed", zap.String("action_id", string(ref.Action.ID())), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	if err := s.investigations.Update(ctx, investigation); err != nil {
		s.warn("failed to persist investigation after dry run", zap.String("investigation_id", string(investigation.ID())), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	s.info("remediation dry run completed",
		zap.String("action_id", string(ref.Action.ID())),
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("service_id", string(profile.ID())),
		zap.String("status", string(result.Status)),
	)
	return toInboundActionResult(result), nil
}

func (s *Service) ExecuteAction(ctx context.Context, command inbound.ExecuteActionCommand) (inbound.ActionResult, error) {
	s.info("remediation execution requested", zap.String("action_id", string(command.ActionID)), zap.String("actor", command.Actor))
	if strings.TrimSpace(command.Actor) == "" {
		return inbound.ActionResult{}, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	ref, investigation, incident, profile, err := s.loadActionContext(ctx, command.ActionID)
	if err != nil {
		s.warn("failed to load remediation action context for execution", zap.String("action_id", string(command.ActionID)), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	policySet, err := s.policies.Default(ctx)
	if err != nil {
		s.warn("failed to load default policy set", zap.String("action_id", string(command.ActionID)), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	evaluation, err := s.evaluator.Evaluate(ctx, outbound.PolicyEvaluationRequest{
		PolicySet: policySet,
		Service:   profile,
		Plan:      ref.Plan,
		Action:    ref.Action,
	})
	if err != nil {
		s.warn("policy evaluation failed", zap.String("action_id", string(ref.Action.ID())), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	s.info("policy evaluation completed",
		zap.String("action_id", string(ref.Action.ID())),
		zap.String("decision", string(evaluation.Decision)),
		zap.String("reason", evaluation.Reason),
	)
	if evaluation.Decision == policydomain.DecisionDeny {
		return inbound.ActionResult{}, fmt.Errorf("%w: %s", ErrPolicyDenied, evaluation.Reason)
	}
	if evaluation.Decision == policydomain.DecisionRequireApproval && ref.Action.ApprovalStatus() != remediationdomain.ApprovalApproved {
		return inbound.ActionResult{}, fmt.Errorf("%w: %s", ErrApprovalRequired, evaluation.Reason)
	}
	action := ref.Action
	if evaluation.Decision == policydomain.DecisionAllow && action.ApprovalStatus() == remediationdomain.ApprovalPending {
		if err := action.Approve("policy:auto", s.clock.Now()); err != nil {
			return inbound.ActionResult{}, err
		}
	}
	result, err := s.executor.Execute(ctx, outbound.ActionExecutionRequest{
		Service: profile,
		Plan:    ref.Plan,
		Action:  action,
		Actor:   command.Actor,
	})
	if err != nil {
		s.warn("remediation execution failed", zap.String("action_id", string(action.ID())), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	if result.Status == remediationdomain.ApprovalFailed {
		if err := action.MarkFailed(result.Message, s.clock.Now()); err != nil {
			return inbound.ActionResult{}, err
		}
	} else {
		if err := action.MarkExecuted(result.Message, s.clock.Now()); err != nil {
			return inbound.ActionResult{}, err
		}
		if err := investigation.Complete(s.clock.Now()); err != nil {
			return inbound.ActionResult{}, err
		}
		if err := incident.Resolve(s.clock.Now()); err != nil {
			return inbound.ActionResult{}, err
		}
	}
	if err := ref.Plan.ReplaceAction(action); err != nil {
		return inbound.ActionResult{}, err
	}
	if err := s.remediations.UpdatePlan(ctx, ref.InvestigationID, ref.Plan); err != nil {
		s.warn("failed to persist remediation execution result", zap.String("action_id", string(action.ID())), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	if err := s.investigations.Update(ctx, investigation); err != nil {
		s.warn("failed to persist investigation after remediation execution", zap.String("investigation_id", string(investigation.ID())), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	if err := s.incidents.Update(ctx, incident); err != nil {
		s.warn("failed to persist incident after remediation execution", zap.String("incident_id", string(incident.ID())), zap.Error(err))
		return inbound.ActionResult{}, err
	}
	result.ActionID = action.ID()
	result.Status = action.ApprovalStatus()
	s.info("remediation execution completed",
		zap.String("action_id", string(action.ID())),
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("incident_id", string(incident.ID())),
		zap.String("status", string(result.Status)),
	)
	return toInboundActionResult(result), nil
}

func (s *Service) loadActionContext(ctx context.Context, actionID remediationdomain.ActionID) (outbound.RemediationActionRef, *investigationdomain.Investigation, *incidentdomain.Incident, *servicedomain.Profile, error) {
	if strings.TrimSpace(string(actionID)) == "" {
		return outbound.RemediationActionRef{}, nil, nil, nil, fmt.Errorf("%w: action id is required", ErrInvalidCommand)
	}
	ref, err := s.remediations.FindAction(ctx, actionID)
	if err != nil {
		return outbound.RemediationActionRef{}, nil, nil, nil, err
	}
	investigation, incident, profile, _, err := s.loadContext(ctx, ref.InvestigationID)
	if err != nil {
		return outbound.RemediationActionRef{}, nil, nil, nil, err
	}
	return ref, investigation, incident, profile, nil
}

func (s *Service) loadContext(ctx context.Context, investigationID investigationdomain.ID) (*investigationdomain.Investigation, *incidentdomain.Incident, *servicedomain.Profile, []*packdomain.Pack, error) {
	if strings.TrimSpace(string(investigationID)) == "" {
		return nil, nil, nil, nil, fmt.Errorf("%w: investigation id is required", ErrInvalidCommand)
	}
	investigation, err := s.investigations.FindByID(ctx, investigationID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	incident, err := s.incidents.FindByID(ctx, investigation.IncidentID())
	if err != nil {
		return nil, nil, nil, nil, err
	}
	profile, err := s.services.FindByID(ctx, servicedomain.ID(investigation.ServiceID()))
	if err != nil {
		return nil, nil, nil, nil, err
	}
	packs := make([]*packdomain.Pack, 0, len(investigation.PackIDs()))
	for _, id := range investigation.PackIDs() {
		pack, err := s.packs.FindByID(ctx, packdomain.ID(id))
		if err != nil {
			return nil, nil, nil, nil, err
		}
		packs = append(packs, pack)
	}
	return investigation, incident, profile, packs, nil
}

func toInboundActionResult(result outbound.ActionExecutionResult) inbound.ActionResult {
	return inbound.ActionResult{
		ActionID:   result.ActionID,
		Status:     result.Status,
		Message:    result.Message,
		ExternalID: result.ExternalID,
	}
}

func (s *Service) info(message string, fields ...zap.Field) {
	if s.log != nil {
		s.log.Info(message, fields...)
	}
}

func (s *Service) warn(message string, fields ...zap.Field) {
	if s.log != nil {
		s.log.Warn(message, fields...)
	}
}
