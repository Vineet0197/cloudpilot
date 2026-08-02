/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package dto

import (
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
)

type StartInvestigationRequest struct {
	ID          string   `json:"id"`
	IncidentID  string   `json:"incident_id"`
	ServiceID   string   `json:"service_id"`
	Environment string   `json:"environment"`
	PackIDs     []string `json:"pack_ids"`
	StartedBy   string   `json:"started_by"`
}

func (r StartInvestigationRequest) ToCommand() inbound.StartInvestigationCommand {
	return inbound.StartInvestigationCommand{
		ID:          investigationdomain.ID(r.ID),
		IncidentID:  incidentdomain.ID(r.IncidentID),
		ServiceID:   servicedomain.ID(r.ServiceID),
		Environment: servicedomain.Environment(r.Environment),
		PackIDs:     toPackIDs(r.PackIDs),
		StartedBy:   r.StartedBy,
	}
}

func (r ActorRequest) ToCollectEvidenceCommand(id string) inbound.CollectEvidenceCommand {
	return inbound.CollectEvidenceCommand{
		InvestigationID: investigationdomain.ID(id),
		Actor:           r.Actor,
	}
}

func (r ActorRequest) ToRankHypothesesCommand(id string) inbound.RankHypothesesCommand {
	return inbound.RankHypothesesCommand{
		InvestigationID: investigationdomain.ID(id),
		Actor:           r.Actor,
	}
}

type InvestigationResponse struct {
	ID          investigationdomain.ID       `json:"id"`
	IncidentID  incidentdomain.ID            `json:"incident_id"`
	ServiceID   incidentdomain.ServiceID     `json:"service_id"`
	Environment incidentdomain.Environment   `json:"environment"`
	PackIDs     []investigationdomain.PackID `json:"pack_ids"`
	Status      investigationdomain.Status   `json:"status"`
	CurrentStep string                       `json:"current_step"`
	StartedBy   string                       `json:"started_by"`
	Timeline    []TimelineEventResponse      `json:"timeline"`
	Evidence    []EvidenceResponse           `json:"evidence"`
	Hypotheses  []HypothesisResponse         `json:"hypotheses"`
	StartedAt   time.Time                    `json:"started_at"`
	UpdatedAt   time.Time                    `json:"updated_at"`
	CompletedAt *time.Time                   `json:"completed_at,omitempty"`
	Failure     string                       `json:"failure,omitempty"`
}

type TimelineEventResponse struct {
	ID        investigationdomain.StepID     `json:"id"`
	Step      string                         `json:"step"`
	Status    investigationdomain.StepStatus `json:"status"`
	Title     string                         `json:"title"`
	Detail    string                         `json:"detail"`
	CreatedAt time.Time                      `json:"created_at"`
}

type EvidenceResponse struct {
	ID          investigationdomain.EvidenceID `json:"id"`
	Source      investigationdomain.Source     `json:"source"`
	Query       string                         `json:"query"`
	RawRef      string                         `json:"raw_ref"`
	Summary     string                         `json:"summary"`
	Severity    investigationdomain.Severity   `json:"severity"`
	Confidence  investigationdomain.Confidence `json:"confidence"`
	CollectedAt time.Time                      `json:"collected_at"`
}

type HypothesisResponse struct {
	ID                       investigationdomain.HypothesisID `json:"id"`
	Statement                string                           `json:"statement"`
	Confidence               investigationdomain.Confidence   `json:"confidence"`
	SupportingEvidenceIDs    []investigationdomain.EvidenceID `json:"supporting_evidence_ids"`
	ContradictingEvidenceIDs []investigationdomain.EvidenceID `json:"contradicting_evidence_ids"`
}

func NewInvestigationResponse(item *investigationdomain.Investigation) InvestigationResponse {
	return InvestigationResponse{
		ID:          item.ID(),
		IncidentID:  item.IncidentID(),
		ServiceID:   item.ServiceID(),
		Environment: item.Environment(),
		PackIDs:     item.PackIDs(),
		Status:      item.Status(),
		CurrentStep: item.CurrentStep(),
		StartedBy:   item.StartedBy(),
		Timeline:    NewTimelineEventResponses(item.Timeline()),
		Evidence:    NewEvidenceResponses(item.Evidence()),
		Hypotheses:  NewHypothesisResponses(item.Hypotheses()),
		StartedAt:   item.StartedAt(),
		UpdatedAt:   item.UpdatedAt(),
		CompletedAt: item.CompletedAt(),
		Failure:     item.Failure(),
	}
}

func NewTimelineEventResponses(items []investigationdomain.TimelineEvent) []TimelineEventResponse {
	result := make([]TimelineEventResponse, 0, len(items))
	for _, item := range items {
		result = append(result, TimelineEventResponse{
			ID:        item.ID,
			Step:      item.Step,
			Status:    item.Status,
			Title:     item.Title,
			Detail:    item.Detail,
			CreatedAt: item.CreatedAt,
		})
	}
	return result
}

func NewEvidenceResponses(items []investigationdomain.Evidence) []EvidenceResponse {
	result := make([]EvidenceResponse, 0, len(items))
	for _, item := range items {
		result = append(result, EvidenceResponse{
			ID:          item.ID(),
			Source:      item.Source(),
			Query:       item.Query(),
			RawRef:      item.RawRef(),
			Summary:     item.Summary(),
			Severity:    item.Severity(),
			Confidence:  item.Confidence(),
			CollectedAt: item.CollectedAt(),
		})
	}
	return result
}

func NewHypothesisResponses(items []investigationdomain.Hypothesis) []HypothesisResponse {
	result := make([]HypothesisResponse, 0, len(items))
	for _, item := range items {
		result = append(result, HypothesisResponse{
			ID:                       item.ID(),
			Statement:                item.Statement(),
			Confidence:               item.Confidence(),
			SupportingEvidenceIDs:    item.SupportingEvidenceIDs(),
			ContradictingEvidenceIDs: item.ContradictingEvidenceIDs(),
		})
	}
	return result
}

func NewInvestigationResponses(items []*investigationdomain.Investigation) []InvestigationResponse {
	result := make([]InvestigationResponse, 0, len(items))
	for _, item := range items {
		result = append(result, NewInvestigationResponse(item))
	}
	return result
}

func toPackIDs(values []string) []investigationdomain.PackID {
	result := make([]investigationdomain.PackID, 0, len(values))
	for _, value := range values {
		result = append(result, investigationdomain.PackID(value))
	}
	return result
}
