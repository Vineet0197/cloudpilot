/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package dto

import (
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
)

type CreateIncidentRequest struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Summary     string `json:"summary"`
	Source      string `json:"source"`
	Severity    string `json:"severity"`
	ServiceID   string `json:"service_id"`
	Environment string `json:"environment"`
	TimeWindow  string `json:"time_window"`
}

func (r CreateIncidentRequest) ToCommand() inbound.CreateIncidentCommand {
	return inbound.CreateIncidentCommand{
		ID:          incidentdomain.ID(r.ID),
		Title:       r.Title,
		Summary:     r.Summary,
		Source:      incidentdomain.Source(r.Source),
		Severity:    incidentdomain.Severity(r.Severity),
		ServiceID:   incidentdomain.ServiceID(r.ServiceID),
		Environment: incidentdomain.Environment(r.Environment),
		TimeWindow:  r.TimeWindow,
	}
}

type UpdateIncidentSeverityRequest struct {
	Severity string `json:"severity"`
	Actor    string `json:"actor"`
}

func (r UpdateIncidentSeverityRequest) ToCommand(id string) inbound.UpdateIncidentSeverityCommand {
	return inbound.UpdateIncidentSeverityCommand{
		ID:       incidentdomain.ID(id),
		Severity: incidentdomain.Severity(r.Severity),
		Actor:    r.Actor,
	}
}

func (r StateChangeRequest) ToCloseIncidentCommand(id string) inbound.CloseIncidentCommand {
	return inbound.CloseIncidentCommand{
		ID:     incidentdomain.ID(id),
		Actor:  r.Actor,
		Reason: r.Reason,
	}
}

func (r StateChangeRequest) ToReopenIncidentCommand(id string) inbound.ReopenIncidentCommand {
	return inbound.ReopenIncidentCommand{
		ID:     incidentdomain.ID(id),
		Actor:  r.Actor,
		Reason: r.Reason,
	}
}

type IncidentResponse struct {
	ID          incidentdomain.ID          `json:"id"`
	Title       string                     `json:"title"`
	Summary     string                     `json:"summary"`
	Source      incidentdomain.Source      `json:"source"`
	Severity    incidentdomain.Severity    `json:"severity"`
	ServiceID   incidentdomain.ServiceID   `json:"service_id"`
	Environment incidentdomain.Environment `json:"environment"`
	TimeWindow  string                     `json:"time_window"`
	Status      incidentdomain.Status      `json:"status"`
	CreatedAt   time.Time                  `json:"created_at"`
	UpdatedAt   time.Time                  `json:"updated_at"`
}

func NewIncidentResponse(item *incidentdomain.Incident) IncidentResponse {
	return IncidentResponse{
		ID:          item.ID(),
		Title:       item.Title(),
		Summary:     item.Summary(),
		Source:      item.Source(),
		Severity:    item.Severity(),
		ServiceID:   item.ServiceID(),
		Environment: item.Environment(),
		TimeWindow:  item.TimeWindow(),
		Status:      item.Status(),
		CreatedAt:   item.CreatedAt(),
		UpdatedAt:   item.UpdatedAt(),
	}
}

func NewIncidentResponses(items []*incidentdomain.Incident) []IncidentResponse {
	result := make([]IncidentResponse, 0, len(items))
	for _, item := range items {
		result = append(result, NewIncidentResponse(item))
	}
	return result
}
