/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package report

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
	"go.uber.org/zap"
)

var (
	ErrMissingDependency = errors.New("missing report use case dependency")
	ErrInvalidQuery      = errors.New("invalid report query")
)

type Service struct {
	incidents      outbound.IncidentRepository
	investigations outbound.InvestigationRepository
	remediations   outbound.RemediationRepository
	log            logger.Logger
}

var _ inbound.ReportUseCase = (*Service)(nil)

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
	return &Service{
		incidents:      deps.Incidents,
		investigations: deps.Investigations,
		remediations:   deps.Remediations,
		log:            deps.Logger,
	}, nil
}

func (s *Service) BuildIncidentReport(ctx context.Context, query inbound.BuildIncidentReportQuery) (inbound.Report, error) {
	s.info("incident report requested",
		zap.String("incident_id", string(query.IncidentID)),
		zap.String("investigation_id", string(query.InvestigationID)),
		zap.String("format", string(query.Format)),
		zap.String("actor", query.Actor),
	)
	if strings.TrimSpace(query.Actor) == "" {
		return inbound.Report{}, fmt.Errorf("%w: actor is required", ErrInvalidQuery)
	}
	if strings.TrimSpace(string(query.IncidentID)) == "" && strings.TrimSpace(string(query.InvestigationID)) == "" {
		return inbound.Report{}, fmt.Errorf("%w: incident id or investigation id is required", ErrInvalidQuery)
	}
	format := query.Format
	if format == "" {
		format = inbound.ReportFormatMarkdown
	}
	if !format.IsValid() {
		return inbound.Report{}, fmt.Errorf("%w: unsupported format %q", ErrInvalidQuery, format)
	}

	investigation, err := s.loadInvestigation(ctx, query)
	if err != nil {
		s.warn("failed to load investigation for incident report", zap.String("incident_id", string(query.IncidentID)), zap.String("investigation_id", string(query.InvestigationID)), zap.Error(err))
		return inbound.Report{}, err
	}
	incident, err := s.incidents.FindByID(ctx, investigation.IncidentID())
	if err != nil {
		s.warn("failed to load incident for report", zap.String("incident_id", string(investigation.IncidentID())), zap.Error(err))
		return inbound.Report{}, err
	}
	plans, err := s.remediations.FindByInvestigationID(ctx, investigation.ID())
	if err != nil && !errors.Is(err, sharederrors.ErrNotFound) {
		s.warn("failed to load remediation plans for report", zap.String("investigation_id", string(investigation.ID())), zap.Error(err))
		return inbound.Report{}, err
	}
	s.info("loaded report context",
		zap.String("incident_id", string(incident.ID())),
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("investigation_status", string(investigation.Status())),
		zap.Int("evidence_count", len(investigation.Evidence())),
		zap.Int("hypothesis_count", len(investigation.Hypotheses())),
		zap.Int("plan_count", len(plans)),
	)

	model := reportModel{
		Incident:      incident,
		Investigation: investigation,
		Plans:         plans,
	}
	switch format {
	case inbound.ReportFormatJSON:
		content, err := buildJSON(model)
		if err != nil {
			return inbound.Report{}, err
		}
		report := inbound.Report{
			IncidentID:      incident.ID(),
			InvestigationID: investigation.ID(),
			Format:          format,
			Content:         content,
			ContentType:     "application/json",
			FileName:        fmt.Sprintf("%s-%s.json", incident.ID(), investigation.ID()),
		}
		s.info("incident report built", zap.String("incident_id", string(incident.ID())), zap.String("investigation_id", string(investigation.ID())), zap.String("format", string(report.Format)))
		return report, nil
	default:
		report := inbound.Report{
			IncidentID:      incident.ID(),
			InvestigationID: investigation.ID(),
			Format:          inbound.ReportFormatMarkdown,
			Content:         buildMarkdown(model),
			ContentType:     "text/markdown; charset=utf-8",
			FileName:        fmt.Sprintf("%s-%s.md", incident.ID(), investigation.ID()),
		}
		s.info("incident report built", zap.String("incident_id", string(incident.ID())), zap.String("investigation_id", string(investigation.ID())), zap.String("format", string(report.Format)))
		return report, nil
	}
}

func (s *Service) loadInvestigation(ctx context.Context, query inbound.BuildIncidentReportQuery) (*investigationdomain.Investigation, error) {
	if strings.TrimSpace(string(query.InvestigationID)) != "" {
		return s.investigations.FindByID(ctx, query.InvestigationID)
	}
	return s.investigations.FindByIncidentID(ctx, query.IncidentID)
}

type reportModel struct {
	Incident      *incidentdomain.Incident
	Investigation *investigationdomain.Investigation
	Plans         []*remediationdomain.Plan
}

func buildMarkdown(model reportModel) string {
	incident := model.Incident
	investigation := model.Investigation
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("# CloudPilot Incident Report: %s\n\n", incident.Title()))
	builder.WriteString("## Incident\n")
	builder.WriteString(fmt.Sprintf("- ID: %s\n", incident.ID()))
	builder.WriteString(fmt.Sprintf("- Service: %s\n", incident.ServiceID()))
	builder.WriteString(fmt.Sprintf("- Environment: %s\n", incident.Environment()))
	builder.WriteString(fmt.Sprintf("- Severity: %s\n", incident.Severity()))
	builder.WriteString(fmt.Sprintf("- Status: %s\n", incident.Status()))
	builder.WriteString(fmt.Sprintf("- Source: %s\n", incident.Source()))
	builder.WriteString(fmt.Sprintf("- Time window: %s\n\n", incident.TimeWindow()))
	builder.WriteString(incident.Summary() + "\n\n")

	builder.WriteString("## Investigation\n")
	builder.WriteString(fmt.Sprintf("- ID: %s\n", investigation.ID()))
	builder.WriteString(fmt.Sprintf("- Status: %s\n", investigation.Status()))
	builder.WriteString(fmt.Sprintf("- Current step: %s\n", investigation.CurrentStep()))
	builder.WriteString(fmt.Sprintf("- Started by: %s\n\n", investigation.StartedBy()))

	builder.WriteString("## Evidence\n")
	if len(investigation.Evidence()) == 0 {
		builder.WriteString("- No evidence collected.\n")
	}
	for _, evidence := range investigation.Evidence() {
		builder.WriteString(fmt.Sprintf("- [%s] %s (confidence %.0f%%)\n", evidence.Source(), evidence.Summary(), float64(evidence.Confidence())*100))
	}
	builder.WriteString("\n## Hypotheses\n")
	if len(investigation.Hypotheses()) == 0 {
		builder.WriteString("- No hypotheses ranked.\n")
	}
	for _, hypothesis := range investigation.Hypotheses() {
		builder.WriteString(fmt.Sprintf("- %.0f%%: %s\n", float64(hypothesis.Confidence())*100, hypothesis.Statement()))
	}
	builder.WriteString("\n## Remediation\n")
	if len(model.Plans) == 0 {
		builder.WriteString("- No remediation plans proposed.\n")
	}
	for _, plan := range model.Plans {
		builder.WriteString(fmt.Sprintf("### %s\n", plan.Title()))
		builder.WriteString(fmt.Sprintf("- Risk: %s\n", plan.Risk()))
		builder.WriteString(fmt.Sprintf("- Blast radius: %s\n", plan.BlastRadius()))
		builder.WriteString(fmt.Sprintf("- Rollback: %s\n", plan.Rollback()))
		for _, action := range plan.Actions() {
			builder.WriteString(fmt.Sprintf("- Action %s: %s on %s, status %s\n", action.ID(), action.Type(), action.Target(), action.ApprovalStatus()))
		}
		builder.WriteString("\n")
	}
	return builder.String()
}

func buildJSON(model reportModel) (string, error) {
	payload := map[string]any{
		"incident":      model.Incident.Snapshot(),
		"investigation": model.Investigation.Snapshot(),
		"remediations":  remediationSnapshots(model.Plans),
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func remediationSnapshots(plans []*remediationdomain.Plan) []remediationdomain.Snapshot {
	result := make([]remediationdomain.Snapshot, 0, len(plans))
	for _, plan := range plans {
		if plan != nil {
			result = append(result, plan.Snapshot())
		}
	}
	return result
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
