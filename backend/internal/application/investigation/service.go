/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package investigation

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
	"go.uber.org/zap"
)

var (
	ErrMissingDependency = errors.New("missing investigation use case dependency")
	ErrInvalidCommand    = errors.New("invalid investigation command")
)

type Service struct {
	incidents      outbound.IncidentRepository
	investigations outbound.InvestigationRepository
	services       outbound.ServiceCatalog
	packs          outbound.PackRegistry
	collectors     []outbound.EvidenceCollector
	ranker         outbound.HypothesisRanker
	clock          clock.Clock
	ids            ids.Generator
	log            logger.Logger
}

var _ inbound.InvestigationUseCase = (*Service)(nil)

func NewService(deps Dependencies) (*Service, error) {
	if deps.Incidents == nil {
		return nil, fmt.Errorf("%w: incident repository", ErrMissingDependency)
	}
	if deps.Investigations == nil {
		return nil, fmt.Errorf("%w: investigation repository", ErrMissingDependency)
	}
	if deps.Services == nil {
		return nil, fmt.Errorf("%w: service catalog", ErrMissingDependency)
	}
	if deps.Packs == nil {
		return nil, fmt.Errorf("%w: pack registry", ErrMissingDependency)
	}
	if deps.Ranker == nil {
		return nil, fmt.Errorf("%w: hypothesis ranker", ErrMissingDependency)
	}
	if deps.Clock == nil {
		deps.Clock = clock.SystemClock{}
	}
	if deps.IDs == nil {
		deps.IDs = ids.UUIDGenerator{}
	}
	return &Service{
		incidents:      deps.Incidents,
		investigations: deps.Investigations,
		services:       deps.Services,
		packs:          deps.Packs,
		collectors:     append([]outbound.EvidenceCollector(nil), deps.Collectors...),
		ranker:         deps.Ranker,
		clock:          deps.Clock,
		ids:            deps.IDs,
		log:            deps.Logger,
	}, nil
}

func (s *Service) StartInvestigation(ctx context.Context, command inbound.StartInvestigationCommand) (*investigationdomain.Investigation, error) {
	s.info("starting investigation workflow",
		zap.String("incident_id", string(command.IncidentID)),
		zap.String("requested_service_id", string(command.ServiceID)),
		zap.Int("requested_pack_count", len(command.PackIDs)),
		zap.String("actor", command.StartedBy),
	)
	if strings.TrimSpace(command.StartedBy) == "" {
		return nil, fmt.Errorf("%w: started by is required", ErrInvalidCommand)
	}
	if strings.TrimSpace(string(command.IncidentID)) == "" {
		return nil, fmt.Errorf("%w: incident id is required", ErrInvalidCommand)
	}

	incident, err := s.incidents.FindByID(ctx, command.IncidentID)
	if err != nil {
		s.warn("failed to load incident for investigation", zap.String("incident_id", string(command.IncidentID)), zap.Error(err))
		return nil, err
	}
	s.info("loaded incident for investigation",
		zap.String("incident_id", string(incident.ID())),
		zap.String("service_id", string(incident.ServiceID())),
		zap.String("environment", string(incident.Environment())),
		zap.String("time_window", incident.TimeWindow()),
	)
	serviceID := command.ServiceID
	if strings.TrimSpace(string(serviceID)) == "" {
		serviceID = servicedomain.ID(incident.ServiceID())
	}
	profile, packs, packIDs, err := s.loadProfileAndPacks(ctx, serviceID, command.PackIDs)
	if err != nil {
		s.warn("failed to load service profile or packs", zap.String("service_id", string(serviceID)), zap.Error(err))
		return nil, err
	}
	s.info("loaded service profile and operation packs",
		zap.String("service_id", string(profile.ID())),
		zap.String("namespace", profile.Namespace()),
		zap.Strings("pack_ids", packIDsToStrings(packIDs)),
		zap.Int("pack_count", len(packs)),
	)

	id := command.ID
	if strings.TrimSpace(string(id)) == "" {
		id = investigationdomain.ID(s.ids.NewID("inv"))
	}
	environment := command.Environment
	if strings.TrimSpace(string(environment)) == "" {
		environment = profile.Environment()
	}
	created, err := investigationdomain.New(investigationdomain.NewInvestigationParams{
		ID:          id,
		IncidentID:  incident.ID(),
		ServiceID:   incidentdomain.ServiceID(profile.ID()),
		Environment: incidentdomain.Environment(environment),
		PackIDs:     packIDs,
		StartedBy:   command.StartedBy,
		StartedAt:   s.clock.Now(),
	})
	if err != nil {
		return nil, err
	}
	if err := created.Start("collect_evidence", s.clock.Now()); err != nil {
		return nil, err
	}
	event, err := investigationdomain.NewTimelineEvent(
		investigationdomain.StepID(s.ids.NewID("step")),
		"start_investigation",
		investigationdomain.StepComplete,
		"Investigation started",
		fmt.Sprintf("Loaded service profile %s and %d operation packs.", profile.ID(), len(packs)),
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}
	if err := created.AddTimelineEvent(event); err != nil {
		return nil, err
	}
	if err := incident.StartInvestigation(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.investigations.Save(ctx, created); err != nil {
		s.warn("failed to persist investigation", zap.String("investigation_id", string(created.ID())), zap.Error(err))
		return nil, err
	}
	if err := s.incidents.Update(ctx, incident); err != nil {
		s.warn("failed to update incident after investigation start", zap.String("incident_id", string(incident.ID())), zap.Error(err))
		return nil, err
	}
	s.info("investigation started",
		zap.String("investigation_id", string(created.ID())),
		zap.String("incident_id", string(created.IncidentID())),
		zap.String("service_id", string(created.ServiceID())),
		zap.String("status", string(created.Status())),
	)
	return created, nil
}

func (s *Service) GetInvestigation(ctx context.Context, query inbound.GetInvestigationQuery) (*investigationdomain.Investigation, error) {
	if strings.TrimSpace(string(query.ID)) == "" {
		return nil, fmt.Errorf("%w: investigation id is required", ErrInvalidCommand)
	}
	return s.investigations.FindByID(ctx, query.ID)
}

func (s *Service) GetInvestigationByIncident(ctx context.Context, query inbound.GetInvestigationByIncidentQuery) (*investigationdomain.Investigation, error) {
	if strings.TrimSpace(string(query.IncidentID)) == "" {
		return nil, fmt.Errorf("%w: incident id is required", ErrInvalidCommand)
	}
	return s.investigations.FindByIncidentID(ctx, query.IncidentID)
}

func (s *Service) ListInvestigations(ctx context.Context, query inbound.ListInvestigationsQuery) ([]*investigationdomain.Investigation, error) {
	return s.investigations.List(ctx, outbound.InvestigationFilter{
		IncidentID:  query.IncidentID,
		ServiceID:   query.ServiceID,
		Environment: query.Environment,
		Status:      query.Status,
		PackID:      query.PackID,
		Limit:       query.Limit,
		Offset:      query.Offset,
	})
}

func (s *Service) CollectEvidence(ctx context.Context, command inbound.CollectEvidenceCommand) (*investigationdomain.Investigation, error) {
	s.info("collect evidence requested", zap.String("investigation_id", string(command.InvestigationID)), zap.String("actor", command.Actor))
	if strings.TrimSpace(command.Actor) == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	investigation, incident, profile, packs, err := s.loadContext(ctx, command.InvestigationID)
	if err != nil {
		s.warn("failed to load investigation context for evidence collection", zap.String("investigation_id", string(command.InvestigationID)), zap.Error(err))
		return nil, err
	}
	s.info("loaded investigation context for evidence collection",
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("incident_id", string(incident.ID())),
		zap.String("service_id", string(profile.ID())),
		zap.String("namespace", profile.Namespace()),
		zap.String("time_window", incident.TimeWindow()),
		zap.Int("pack_count", len(packs)),
		zap.Int("collector_count", len(s.collectors)),
	)
	request := outbound.EvidenceCollectionRequest{
		IncidentID:      incident.ID(),
		InvestigationID: investigation.ID(),
		Service:         profile,
		Packs:           packs,
		TimeWindow:      incident.TimeWindow(),
		Signals:         profile.Signals(),
	}
	collectedCount := 0
	failedCollectorCount := 0
	for _, collector := range s.collectors {
		if collector == nil {
			s.warn("skipping nil evidence collector", zap.String("investigation_id", string(investigation.ID())))
			continue
		}
		collectorName := collector.Name()
		if !collector.Supports(ctx, request) {
			s.info("evidence collector skipped",
				zap.String("investigation_id", string(investigation.ID())),
				zap.String("collector", collectorName),
				zap.String("service_id", string(profile.ID())),
			)
			continue
		}
		s.info("evidence collector started",
			zap.String("investigation_id", string(investigation.ID())),
			zap.String("collector", collectorName),
			zap.String("service_id", string(profile.ID())),
			zap.String("namespace", profile.Namespace()),
		)
		items, err := collector.Collect(ctx, request)
		if err != nil {
			s.warn("evidence collector failed",
				zap.String("investigation_id", string(investigation.ID())),
				zap.String("collector", collectorName),
				zap.Error(err),
			)
			failedCollectorCount++
			failureEvidence, evidenceErr := s.newCollectorFailureEvidence(collectorName, err)
			if evidenceErr != nil {
				return nil, evidenceErr
			}
			if err := s.addEvidence(investigation, failureEvidence, collectorName); err != nil {
				return nil, err
			}
			collectedCount++
			continue
		}
		s.info("evidence collector completed",
			zap.String("investigation_id", string(investigation.ID())),
			zap.String("collector", collectorName),
			zap.Int("evidence_count", len(items)),
		)
		for _, item := range items {
			if err := s.addEvidence(investigation, item, collectorName); err != nil {
				return nil, err
			}
			collectedCount++
		}
	}
	event, err := investigationdomain.NewTimelineEvent(
		investigationdomain.StepID(s.ids.NewID("step")),
		"collect_evidence",
		investigationdomain.StepComplete,
		"Evidence collected",
		evidenceCollectionSummary(collectedCount, failedCollectorCount),
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}
	if err := investigation.AddTimelineEvent(event); err != nil {
		return nil, err
	}
	if err := investigation.AdvanceStep("rank_hypotheses", s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.investigations.Update(ctx, investigation); err != nil {
		s.warn("failed to persist collected evidence", zap.String("investigation_id", string(investigation.ID())), zap.Error(err))
		return nil, err
	}
	s.info("evidence collection completed",
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("incident_id", string(incident.ID())),
		zap.String("service_id", string(profile.ID())),
		zap.Int("evidence_count", collectedCount),
		zap.Int("failed_collector_count", failedCollectorCount),
	)
	return investigation, nil
}

func (s *Service) RankHypotheses(ctx context.Context, command inbound.RankHypothesesCommand) (*investigationdomain.Investigation, error) {
	s.info("rank hypotheses requested", zap.String("investigation_id", string(command.InvestigationID)), zap.String("actor", command.Actor))
	if strings.TrimSpace(command.Actor) == "" {
		return nil, fmt.Errorf("%w: actor is required", ErrInvalidCommand)
	}
	investigation, incident, profile, packs, err := s.loadContext(ctx, command.InvestigationID)
	if err != nil {
		s.warn("failed to load investigation context for hypothesis ranking", zap.String("investigation_id", string(command.InvestigationID)), zap.Error(err))
		return nil, err
	}
	s.info("loaded investigation context for hypothesis ranking",
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("incident_id", string(incident.ID())),
		zap.String("service_id", string(profile.ID())),
		zap.Int("evidence_count", len(investigation.Evidence())),
	)
	hypotheses, err := s.ranker.Rank(ctx, outbound.HypothesisRankingRequest{
		Incident:      incident,
		Investigation: investigation,
		Service:       profile,
		Packs:         packs,
		Evidence:      investigation.Evidence(),
	})
	if err != nil {
		s.warn("hypothesis ranker failed", zap.String("investigation_id", string(investigation.ID())), zap.Error(err))
		return nil, err
	}
	for _, hypothesis := range hypotheses {
		if err := investigation.AddHypothesis(hypothesis); err != nil {
			return nil, err
		}
	}
	event, err := investigationdomain.NewTimelineEvent(
		investigationdomain.StepID(s.ids.NewID("step")),
		"rank_hypotheses",
		investigationdomain.StepComplete,
		"Hypotheses ranked",
		fmt.Sprintf("Ranked %d hypotheses.", len(hypotheses)),
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}
	if err := investigation.AddTimelineEvent(event); err != nil {
		return nil, err
	}
	if err := investigation.AwaitApproval(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := incident.AwaitApproval(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.investigations.Update(ctx, investigation); err != nil {
		return nil, err
	}
	if err := s.incidents.Update(ctx, incident); err != nil {
		s.warn("failed to update incident after hypothesis ranking", zap.String("incident_id", string(incident.ID())), zap.Error(err))
		return nil, err
	}
	s.info("hypotheses ranked",
		zap.String("investigation_id", string(investigation.ID())),
		zap.String("incident_id", string(incident.ID())),
		zap.Int("hypothesis_count", len(hypotheses)),
		zap.String("status", string(investigation.Status())),
	)
	return investigation, nil
}

func (s *Service) loadContext(ctx context.Context, investigationID investigationdomain.ID) (*investigationdomain.Investigation, *incidentdomain.Incident, *servicedomain.Profile, []*packdomain.Pack, error) {
	if strings.TrimSpace(string(investigationID)) == "" {
		return nil, nil, nil, nil, fmt.Errorf("%w: investigation id is required", ErrInvalidCommand)
	}
	investigation, err := s.investigations.FindByID(ctx, investigationID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	s.info("loaded investigation", zap.String("investigation_id", string(investigation.ID())), zap.String("incident_id", string(investigation.IncidentID())))
	incident, err := s.incidents.FindByID(ctx, investigation.IncidentID())
	if err != nil {
		return nil, nil, nil, nil, err
	}
	s.info("loaded incident for investigation context", zap.String("incident_id", string(incident.ID())), zap.String("service_id", string(incident.ServiceID())))
	profile, packs, _, err := s.loadProfileAndPacks(ctx, servicedomain.ID(investigation.ServiceID()), investigation.PackIDs())
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return investigation, incident, profile, packs, nil
}

func (s *Service) loadProfileAndPacks(ctx context.Context, serviceID servicedomain.ID, requestedPackIDs []investigationdomain.PackID) (*servicedomain.Profile, []*packdomain.Pack, []investigationdomain.PackID, error) {
	if strings.TrimSpace(string(serviceID)) == "" {
		return nil, nil, nil, fmt.Errorf("%w: service id is required", ErrInvalidCommand)
	}
	profile, err := s.services.FindByID(ctx, serviceID)
	if err != nil {
		return nil, nil, nil, err
	}
	s.info("loaded service profile", zap.String("service_id", string(profile.ID())), zap.String("namespace", profile.Namespace()))
	packIDs := requestedPackIDs
	if len(packIDs) == 0 {
		for _, id := range profile.PackIDs() {
			packIDs = append(packIDs, investigationdomain.PackID(id))
		}
	}
	packs := make([]*packdomain.Pack, 0, len(packIDs))
	resolvedPackIDs := make([]investigationdomain.PackID, 0, len(packIDs))
	seen := map[investigationdomain.PackID]struct{}{}
	for _, id := range packIDs {
		id = investigationdomain.PackID(strings.TrimSpace(string(id)))
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		pack, err := s.packs.FindByID(ctx, packdomain.ID(id))
		if err != nil {
			return nil, nil, nil, err
		}
		s.info("loaded operation pack", zap.String("pack_id", string(id)), zap.String("service_id", string(serviceID)))
		packs = append(packs, pack)
		resolvedPackIDs = append(resolvedPackIDs, id)
		seen[id] = struct{}{}
	}
	if len(resolvedPackIDs) == 0 {
		return nil, nil, nil, fmt.Errorf("%w: at least one pack is required", ErrInvalidCommand)
	}
	return profile, packs, resolvedPackIDs, nil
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

func (s *Service) addEvidence(investigation *investigationdomain.Investigation, evidence investigationdomain.Evidence, collectorName string) error {
	if err := investigation.AddEvidence(evidence); err != nil {
		if errors.Is(err, investigationdomain.ErrDuplicateEvidence) {
			s.info("skipping duplicate evidence",
				zap.String("investigation_id", string(investigation.ID())),
				zap.String("collector", collectorName),
				zap.String("evidence_id", string(evidence.ID())),
			)
			return nil
		}
		s.warn("failed to add evidence to investigation",
			zap.String("investigation_id", string(investigation.ID())),
			zap.String("collector", collectorName),
			zap.String("evidence_id", string(evidence.ID())),
			zap.Error(err),
		)
		return err
	}
	return nil
}

func (s *Service) newCollectorFailureEvidence(collectorName string, err error) (investigationdomain.Evidence, error) {
	message := fmt.Sprintf("Evidence collector %s failed: %s", collectorName, truncateForEvidence(err.Error()))
	return investigationdomain.NewEvidence(investigationdomain.NewEvidenceParams{
		ID:          investigationdomain.EvidenceID(s.ids.NewID("ev")),
		Source:      investigationdomain.Source(collectorName),
		Query:       "collector execution",
		RawRef:      "collector://" + collectorName,
		Summary:     message,
		Severity:    investigationdomain.SeverityCritical,
		Confidence:  investigationdomain.Confidence(1),
		CollectedAt: s.clock.Now(),
	})
}

func evidenceCollectionSummary(collectedCount int, failedCollectorCount int) string {
	if failedCollectorCount == 0 {
		return fmt.Sprintf("Collected %d evidence items.", collectedCount)
	}
	return fmt.Sprintf("Collected %d evidence items with %d collector failures.", collectedCount, failedCollectorCount)
}

func truncateForEvidence(value string) string {
	const maxLength = 500
	trimmed := strings.TrimSpace(value)
	if len(trimmed) <= maxLength {
		return trimmed
	}
	return trimmed[:maxLength] + "...[truncated]"
}

func packIDsToStrings(packIDs []investigationdomain.PackID) []string {
	result := make([]string, 0, len(packIDs))
	for _, packID := range packIDs {
		result = append(result, string(packID))
	}
	return result
}
