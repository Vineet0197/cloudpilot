/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package planning

import (
	"encoding/json"
	"fmt"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

func investigationContextForRanking(request outbound.HypothesisRankingRequest) (string, error) {
	payload := map[string]any{
		"incident": incidentPayload(request.Incident),
		"service":  servicePayload(request.Service),
		"evidence": evidencePayload(request.Evidence),
	}
	return marshalPromptPayload(payload)
}

func investigationContextForPlanning(request outbound.RemediationPlanningRequest) (string, error) {
	payload := map[string]any{
		"incident":   incidentPayload(request.Incident),
		"service":    servicePayload(request.Service),
		"evidence":   evidencePayload(request.Evidence),
		"hypotheses": hypothesesPayload(request.Hypotheses),
	}
	return marshalPromptPayload(payload)
}

func incidentPayload(item *incidentdomain.Incident) map[string]any {
	return map[string]any{
		"id":          item.ID(),
		"title":       item.Title(),
		"summary":     item.Summary(),
		"source":      item.Source(),
		"severity":    item.Severity(),
		"service_id":  item.ServiceID(),
		"environment": item.Environment(),
		"time_window": item.TimeWindow(),
		"status":      item.Status(),
	}
}

func servicePayload(item *servicedomain.Profile) map[string]any {
	return map[string]any{
		"id":          item.ID(),
		"name":        item.Name(),
		"environment": item.Environment(),
		"namespace":   item.Namespace(),
		"selectors":   item.Selectors(),
		"signals":     item.Signals(),
		"pack_ids":    item.PackIDs(),
	}
}

func marshalPromptPayload(payload map[string]any) (string, error) {
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Use only this CloudPilot investigation context. Do not assume facts not present in evidence.\n%s", data), nil
}

func evidencePayload(items []investigation.Evidence) []map[string]any {
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		result = append(result, map[string]any{
			"id":           item.ID(),
			"source":       item.Source(),
			"query":        item.Query(),
			"raw_ref":      item.RawRef(),
			"summary":      item.Summary(),
			"severity":     item.Severity(),
			"confidence":   item.Confidence(),
			"collected_at": item.CollectedAt(),
		})
	}
	return result
}

func hypothesesPayload(items []investigation.Hypothesis) []map[string]any {
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		result = append(result, map[string]any{
			"id":                         item.ID(),
			"statement":                  item.Statement(),
			"confidence":                 item.Confidence(),
			"supporting_evidence_ids":    item.SupportingEvidenceIDs(),
			"contradicting_evidence_ids": item.ContradictingEvidenceIDs(),
		})
	}
	return result
}
