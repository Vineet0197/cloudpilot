/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package workflow

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	workflowdomain "github.com/Vineet0197/cloudpilot/internal/domain/workflow"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
	"go.uber.org/zap"
)

var (
	ErrMissingDependency = errors.New("missing workflow use case dependency")
	ErrInvalidCommand    = errors.New("invalid workflow command")
	ErrRunAlreadyActive  = errors.New("workflow run already active")
)

type Service struct {
	runs           outbound.WorkflowRunRepository
	events         outbound.ProgressEventRepository
	investigations inbound.InvestigationUseCase
	remediations   inbound.RemediationUseCase
	reports        inbound.ReportUseCase
	clock          clock.Clock
	ids            ids.Generator
	policy         workflowdomain.Policy
	log            logger.Logger
}

var _ inbound.WorkflowUseCase = (*Service)(nil)

func NewService(deps Dependencies) (*Service, error) {
	if deps.Runs == nil {
		return nil, fmt.Errorf("%w: workflow run repository", ErrMissingDependency)
	}
	if deps.Events == nil {
		return nil, fmt.Errorf("%w: progress event repository", ErrMissingDependency)
	}
	if deps.Investigations == nil {
		return nil, fmt.Errorf("%w: investigation use case", ErrMissingDependency)
	}
	if deps.Remediations == nil {
		return nil, fmt.Errorf("%w: remediation use case", ErrMissingDependency)
	}
	if deps.Reports == nil {
		return nil, fmt.Errorf("%w: report use case", ErrMissingDependency)
	}
	if deps.Clock == nil {
		deps.Clock = clock.SystemClock{}
	}
	if deps.IDs == nil {
		deps.IDs = ids.UUIDGenerator{}
	}
	if deps.Policy == (workflowdomain.Policy{}) {
		deps.Policy = workflowdomain.DefaultPolicy()
	}
	return &Service{
		runs:           deps.Runs,
		events:         deps.Events,
		investigations: deps.Investigations,
		remediations:   deps.Remediations,
		reports:        deps.Reports,
		clock:          deps.Clock,
		ids:            deps.IDs,
		policy:         deps.Policy,
		log:            deps.Logger,
	}, nil
}

func (s *Service) StartInvestigationRun(ctx context.Context, command inbound.StartInvestigationRunCommand) (*workflowdomain.Run, error) {
	if strings.TrimSpace(command.Actor) == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	if strings.TrimSpace(string(command.InvestigationID)) == "" {
		return nil, fmt.Errorf("%w: investigation id is required", ErrInvalidCommand)
	}
	if _, err := s.investigations.GetInvestigation(ctx, inbound.GetInvestigationQuery{ID: command.InvestigationID}); err != nil {
		return nil, err
	}
	latest, err := s.runs.FindLatestByInvestigationID(ctx, command.InvestigationID)
	if err != nil && !errors.Is(err, sharederrors.ErrNotFound) {
		return nil, err
	}
	if err == nil && !latest.Status().IsTerminal() {
		return nil, fmt.Errorf("%w: %s", ErrRunAlreadyActive, latest.ID())
	}
	run, err := workflowdomain.NewRun(workflowdomain.NewRunParams{
		ID:              workflowdomain.RunID(s.ids.NewID("run")),
		InvestigationID: command.InvestigationID,
		Actor:           command.Actor,
		StartedAt:       s.clock.Now(),
	})
	if err != nil {
		return nil, err
	}
	if err := s.runs.Save(ctx, run); err != nil {
		return nil, err
	}
	if err := s.emit(ctx, run.ID(), workflowdomain.StepCollectEvidence, workflowdomain.EventStatusInfo, "Workflow run accepted", "CloudPilot will collect evidence, rank hypotheses, propose remediation, and build a report.", 1); err != nil {
		return nil, err
	}
	s.info("workflow run accepted", zap.String("run_id", string(run.ID())), zap.String("investigation_id", string(run.InvestigationID())), zap.String("actor", run.Actor()))
	go s.execute(context.Background(), run.Snapshot())
	return run, nil
}

func (s *Service) GetLatestRun(ctx context.Context, query inbound.GetWorkflowRunQuery) (*workflowdomain.Run, error) {
	if strings.TrimSpace(string(query.InvestigationID)) == "" {
		return nil, fmt.Errorf("%w: investigation id is required", ErrInvalidCommand)
	}
	return s.runs.FindLatestByInvestigationID(ctx, query.InvestigationID)
}

func (s *Service) ListProgressEvents(ctx context.Context, query inbound.ListProgressEventsQuery) ([]workflowdomain.ProgressEvent, error) {
	runID, err := s.resolveRunID(ctx, query)
	if err != nil {
		return nil, err
	}
	return s.events.ListByRunID(ctx, runID)
}

func (s *Service) SubscribeProgressEvents(ctx context.Context, query inbound.ListProgressEventsQuery) (<-chan workflowdomain.ProgressEvent, func(), error) {
	runID, err := s.resolveRunID(ctx, query)
	if err != nil {
		return nil, nil, err
	}
	return s.events.Subscribe(ctx, runID)
}

func (s *Service) execute(ctx context.Context, snapshot workflowdomain.RunSnapshot) {
	run, err := workflowdomain.RehydrateRun(snapshot)
	if err != nil {
		s.warn("failed to rehydrate workflow run", zap.String("run_id", string(snapshot.ID)), zap.Error(err))
		return
	}
	steps := []struct {
		step   workflowdomain.Step
		policy workflowdomain.StepPolicy
		fn     func(context.Context) error
	}{
		{workflowdomain.StepCollectEvidence, s.policy.CollectEvidence, func(stepCtx context.Context) error {
			_, err := s.investigations.CollectEvidence(stepCtx, inbound.CollectEvidenceCommand{InvestigationID: run.InvestigationID(), Actor: run.Actor()})
			return err
		}},
		{workflowdomain.StepRankHypotheses, s.policy.RankHypotheses, func(stepCtx context.Context) error {
			_, err := s.investigations.RankHypotheses(stepCtx, inbound.RankHypothesesCommand{InvestigationID: run.InvestigationID(), Actor: run.Actor()})
			return err
		}},
		{workflowdomain.StepProposeRemediation, s.policy.ProposeRemediation, func(stepCtx context.Context) error {
			_, err := s.remediations.ProposeRemediation(stepCtx, inbound.ProposeRemediationCommand{InvestigationID: run.InvestigationID(), Actor: run.Actor()})
			return err
		}},
		{workflowdomain.StepReportReady, s.policy.BuildReport, func(stepCtx context.Context) error {
			report, err := s.reports.BuildIncidentReport(stepCtx, inbound.BuildIncidentReportQuery{
				InvestigationID: run.InvestigationID(),
				Format:          inbound.ReportFormatMarkdown,
				Actor:           run.Actor(),
			})
			if err != nil {
				return err
			}
			run.Complete(report.FileName, s.clock.Now())
			return nil
		}},
	}
	for _, step := range steps {
		run.Advance(step.step, s.clock.Now())
		if err := s.runs.Update(ctx, run); err != nil {
			s.warn("failed to update workflow run step", zap.String("run_id", string(run.ID())), zap.String("step", string(step.step)), zap.Error(err))
		}
		if err := s.runStep(ctx, run, step.step, step.policy, step.fn); err != nil {
			run.Fail(err.Error(), s.clock.Now())
			_ = s.runs.Update(ctx, run)
			_ = s.emit(ctx, run.ID(), workflowdomain.StepWorkflowFailed, workflowdomain.EventStatusFailed, "Workflow failed", err.Error(), 1)
			s.warn("workflow run failed", zap.String("run_id", string(run.ID())), zap.String("step", string(step.step)), zap.Error(err))
			return
		}
		if step.step == workflowdomain.StepProposeRemediation {
			run.AwaitReview(s.clock.Now())
			_ = s.runs.Update(ctx, run)
			_ = s.emit(ctx, run.ID(), workflowdomain.StepAwaitApproval, workflowdomain.EventStatusInfo, "Remediation is ready for review", "Review, approve, reject, dry-run, or execute the proposed actions from the dashboard.", 1)
		}
	}
	if run.Status() != workflowdomain.RunStatusCompleted {
		run.Complete("", s.clock.Now())
	}
	_ = s.runs.Update(ctx, run)
	_ = s.emit(ctx, run.ID(), workflowdomain.StepWorkflowCompleted, workflowdomain.EventStatusCompleted, "Workflow completed", "Report context is ready for the dashboard.", 1)
	s.info("workflow run completed", zap.String("run_id", string(run.ID())), zap.String("investigation_id", string(run.InvestigationID())), zap.String("report_file", run.ReportFileName()))
}

func (s *Service) runStep(ctx context.Context, run *workflowdomain.Run, step workflowdomain.Step, policy workflowdomain.StepPolicy, fn func(context.Context) error) error {
	policy = policy.Normalized()
	var lastErr error
	for attempt := 1; attempt <= policy.MaxAttempts; attempt++ {
		if attempt == 1 {
			_ = s.emit(ctx, run.ID(), step, workflowdomain.EventStatusStarted, stepStartedMessage(step), "", attempt)
		} else {
			_ = s.emit(ctx, run.ID(), step, workflowdomain.EventStatusRetrying, stepRetryMessage(step), lastErr.Error(), attempt)
			if policy.RetryDelay > 0 {
				time.Sleep(policy.RetryDelay)
			}
		}
		stepCtx, cancel := context.WithTimeout(ctx, policy.Timeout)
		err := fn(stepCtx)
		cancel()
		if err == nil {
			_ = s.emit(ctx, run.ID(), step, workflowdomain.EventStatusCompleted, stepCompletedMessage(step), fmt.Sprintf("attempt=%d timeout=%s", attempt, policy.Timeout), attempt)
			return nil
		}
		lastErr = err
	}
	return fmt.Errorf("%s failed after %d attempt(s): %w", step, policy.MaxAttempts, lastErr)
}

func (s *Service) resolveRunID(ctx context.Context, query inbound.ListProgressEventsQuery) (workflowdomain.RunID, error) {
	if strings.TrimSpace(string(query.RunID)) != "" {
		return query.RunID, nil
	}
	if strings.TrimSpace(string(query.InvestigationID)) == "" {
		return "", fmt.Errorf("%w: investigation id or run id is required", ErrInvalidCommand)
	}
	run, err := s.runs.FindLatestByInvestigationID(ctx, query.InvestigationID)
	if err != nil {
		return "", err
	}
	return run.ID(), nil
}

func (s *Service) emit(ctx context.Context, runID workflowdomain.RunID, step workflowdomain.Step, status workflowdomain.EventStatus, message string, detail string, attempt int) error {
	event, err := workflowdomain.NewProgressEvent(workflowdomain.NewProgressEventParams{
		ID:        workflowdomain.EventID(s.ids.NewID("evt")),
		RunID:     runID,
		Step:      step,
		Status:    status,
		Message:   message,
		Detail:    detail,
		Attempt:   attempt,
		CreatedAt: s.clock.Now(),
	})
	if err != nil {
		return err
	}
	s.info("workflow progress", zap.String("run_id", string(runID)), zap.String("step", string(step)), zap.String("status", string(status)), zap.String("message", message), zap.Int("attempt", attempt))
	return s.events.Append(ctx, event)
}

func stepStartedMessage(step workflowdomain.Step) string {
	switch step {
	case workflowdomain.StepCollectEvidence:
		return "Collecting evidence"
	case workflowdomain.StepRankHypotheses:
		return "Ranking hypotheses"
	case workflowdomain.StepProposeRemediation:
		return "Preparing remediation plan"
	case workflowdomain.StepReportReady:
		return "Building report"
	default:
		return "Running workflow step"
	}
}

func stepCompletedMessage(step workflowdomain.Step) string {
	switch step {
	case workflowdomain.StepCollectEvidence:
		return "Evidence collected and published"
	case workflowdomain.StepRankHypotheses:
		return "Hypotheses ranked with confidence"
	case workflowdomain.StepProposeRemediation:
		return "Remediation proposal created"
	case workflowdomain.StepReportReady:
		return "Report generated"
	default:
		return "Workflow step completed"
	}
}

func stepRetryMessage(step workflowdomain.Step) string {
	return fmt.Sprintf("Retrying %s", step)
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
