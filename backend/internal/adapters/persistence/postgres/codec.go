/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package postgres

import (
	"encoding/json"
	"time"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	remediationdomain "github.com/Vineet0197/cloudpilot/internal/domain/remediation"
)

type investigationRecord struct {
	ID          investigationdomain.ID              `json:"id"`
	IncidentID  incidentdomain.ID                   `json:"incident_id"`
	ServiceID   incidentdomain.ServiceID            `json:"service_id"`
	Environment incidentdomain.Environment          `json:"environment"`
	PackIDs     []investigationdomain.PackID        `json:"pack_ids"`
	Status      investigationdomain.Status          `json:"status"`
	CurrentStep string                              `json:"current_step"`
	StartedBy   string                              `json:"started_by"`
	Timeline    []investigationdomain.TimelineEvent `json:"timeline"`
	Evidence    []evidenceRecord                    `json:"evidence"`
	Hypotheses  []hypothesisRecord                  `json:"hypotheses"`
	StartedAt   time.Time                           `json:"started_at"`
	UpdatedAt   time.Time                           `json:"updated_at"`
	CompletedAt *time.Time                          `json:"completed_at,omitempty"`
	Failure     string                              `json:"failure,omitempty"`
}

type evidenceRecord struct {
	ID          investigationdomain.EvidenceID `json:"id"`
	Source      investigationdomain.Source     `json:"source"`
	Query       string                         `json:"query"`
	RawRef      string                         `json:"raw_ref"`
	Summary     string                         `json:"summary"`
	Severity    investigationdomain.Severity   `json:"severity"`
	Confidence  investigationdomain.Confidence `json:"confidence"`
	CollectedAt time.Time                      `json:"collected_at"`
}

type hypothesisRecord struct {
	ID                       investigationdomain.HypothesisID `json:"id"`
	Statement                string                           `json:"statement"`
	Confidence               investigationdomain.Confidence   `json:"confidence"`
	SupportingEvidenceIDs    []investigationdomain.EvidenceID `json:"supporting_evidence_ids"`
	ContradictingEvidenceIDs []investigationdomain.EvidenceID `json:"contradicting_evidence_ids"`
}

type remediationRecord struct {
	Plans []planRecord `json:"plans"`
}

type planRecord struct {
	ID               remediationdomain.ID   `json:"id"`
	Title            string                 `json:"title"`
	Risk             remediationdomain.Risk `json:"risk"`
	BlastRadius      string                 `json:"blast_radius"`
	Steps            []string               `json:"steps"`
	Rollback         string                 `json:"rollback"`
	RequiresApproval bool                   `json:"requires_approval"`
	Actions          []actionRecord         `json:"actions"`
}

type actionRecord struct {
	ID             remediationdomain.ActionID       `json:"id"`
	RemediationID  remediationdomain.ID             `json:"remediation_id"`
	Type           remediationdomain.ActionType     `json:"type"`
	Target         string                           `json:"target"`
	Payload        map[string]any                   `json:"payload"`
	DryRunResult   string                           `json:"dry_run_result"`
	ApprovalStatus remediationdomain.ApprovalStatus `json:"approval_status"`
	Result         string                           `json:"result"`
	ApprovedBy     string                           `json:"approved_by"`
	ApprovedAt     *time.Time                       `json:"approved_at,omitempty"`
	ExecutedAt     *time.Time                       `json:"executed_at,omitempty"`
}

func marshalJSON(value any) ([]byte, error) {
	return json.Marshal(value)
}

func unmarshalJSON(data []byte, target any) error {
	return json.Unmarshal(data, target)
}

func investigationRecordFromSnapshot(snapshot investigationdomain.Snapshot) investigationRecord {
	evidence := make([]evidenceRecord, 0, len(snapshot.Evidence))
	for _, item := range snapshot.Evidence {
		evidence = append(evidence, evidenceRecord{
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
	hypotheses := make([]hypothesisRecord, 0, len(snapshot.Hypotheses))
	for _, item := range snapshot.Hypotheses {
		hypotheses = append(hypotheses, hypothesisRecord{
			ID:                       item.ID(),
			Statement:                item.Statement(),
			Confidence:               item.Confidence(),
			SupportingEvidenceIDs:    item.SupportingEvidenceIDs(),
			ContradictingEvidenceIDs: item.ContradictingEvidenceIDs(),
		})
	}
	return investigationRecord{
		ID:          snapshot.ID,
		IncidentID:  snapshot.IncidentID,
		ServiceID:   snapshot.ServiceID,
		Environment: snapshot.Environment,
		PackIDs:     append([]investigationdomain.PackID(nil), snapshot.PackIDs...),
		Status:      snapshot.Status,
		CurrentStep: snapshot.CurrentStep,
		StartedBy:   snapshot.StartedBy,
		Timeline:    append([]investigationdomain.TimelineEvent(nil), snapshot.Timeline...),
		Evidence:    evidence,
		Hypotheses:  hypotheses,
		StartedAt:   snapshot.StartedAt,
		UpdatedAt:   snapshot.UpdatedAt,
		CompletedAt: snapshot.CompletedAt,
		Failure:     snapshot.Failure,
	}
}

func (r investigationRecord) snapshot() (investigationdomain.Snapshot, error) {
	evidence := make([]investigationdomain.Evidence, 0, len(r.Evidence))
	for _, item := range r.Evidence {
		value, err := investigationdomain.NewEvidence(investigationdomain.NewEvidenceParams{
			ID:          item.ID,
			Source:      item.Source,
			Query:       item.Query,
			RawRef:      item.RawRef,
			Summary:     item.Summary,
			Severity:    item.Severity,
			Confidence:  item.Confidence,
			CollectedAt: item.CollectedAt,
		})
		if err != nil {
			return investigationdomain.Snapshot{}, err
		}
		evidence = append(evidence, value)
	}
	hypotheses := make([]investigationdomain.Hypothesis, 0, len(r.Hypotheses))
	for _, item := range r.Hypotheses {
		value, err := investigationdomain.NewHypothesis(investigationdomain.NewHypothesisParams{
			ID:                       item.ID,
			Statement:                item.Statement,
			Confidence:               item.Confidence,
			SupportingEvidenceIDs:    item.SupportingEvidenceIDs,
			ContradictingEvidenceIDs: item.ContradictingEvidenceIDs,
		})
		if err != nil {
			return investigationdomain.Snapshot{}, err
		}
		hypotheses = append(hypotheses, value)
	}
	return investigationdomain.Snapshot{
		ID:          r.ID,
		IncidentID:  r.IncidentID,
		ServiceID:   r.ServiceID,
		Environment: r.Environment,
		PackIDs:     append([]investigationdomain.PackID(nil), r.PackIDs...),
		Status:      r.Status,
		CurrentStep: r.CurrentStep,
		StartedBy:   r.StartedBy,
		Timeline:    append([]investigationdomain.TimelineEvent(nil), r.Timeline...),
		Evidence:    evidence,
		Hypotheses:  hypotheses,
		StartedAt:   r.StartedAt,
		UpdatedAt:   r.UpdatedAt,
		CompletedAt: r.CompletedAt,
		Failure:     r.Failure,
	}, nil
}

func remediationRecordFromPlans(plans []*remediationdomain.Plan) remediationRecord {
	result := remediationRecord{Plans: []planRecord{}}
	for _, plan := range plans {
		if plan == nil {
			continue
		}
		actions := make([]actionRecord, 0, len(plan.Actions()))
		for _, action := range plan.Actions() {
			actions = append(actions, actionRecord{
				ID:             action.ID(),
				RemediationID:  action.RemediationID(),
				Type:           action.Type(),
				Target:         action.Target(),
				Payload:        action.Payload(),
				DryRunResult:   action.DryRunResult(),
				ApprovalStatus: action.ApprovalStatus(),
				Result:         action.Result(),
				ApprovedBy:     action.ApprovedBy(),
				ApprovedAt:     action.ApprovedAt(),
				ExecutedAt:     action.ExecutedAt(),
			})
		}
		result.Plans = append(result.Plans, planRecord{
			ID:               plan.ID(),
			Title:            plan.Title(),
			Risk:             plan.Risk(),
			BlastRadius:      plan.BlastRadius(),
			Steps:            plan.Steps(),
			Rollback:         plan.Rollback(),
			RequiresApproval: plan.RequiresApproval(),
			Actions:          actions,
		})
	}
	return result
}

func (r remediationRecord) plans() ([]*remediationdomain.Plan, error) {
	plans := make([]*remediationdomain.Plan, 0, len(r.Plans))
	for _, item := range r.Plans {
		actions := make([]remediationdomain.Action, 0, len(item.Actions))
		for _, action := range item.Actions {
			value, err := remediationdomain.NewAction(remediationdomain.NewActionParams{
				ID:            action.ID,
				RemediationID: item.ID,
				Type:          action.Type,
				Target:        action.Target,
				Payload:       action.Payload,
				DryRunResult:  action.DryRunResult,
			})
			if err != nil {
				return nil, err
			}
			switch action.ApprovalStatus {
			case remediationdomain.ApprovalApproved:
				if err := value.Approve(nonEmpty(action.ApprovedBy, "system"), timeOrNow(action.ApprovedAt)); err != nil {
					return nil, err
				}
			case remediationdomain.ApprovalRejected:
				if err := value.Reject(nonEmpty(action.Result, "Rejected by operator.")); err != nil {
					return nil, err
				}
			case remediationdomain.ApprovalExecuted:
				if err := value.Approve(nonEmpty(action.ApprovedBy, "system"), timeOrNow(action.ApprovedAt)); err != nil {
					return nil, err
				}
				if err := value.MarkExecuted(nonEmpty(action.Result, "Executed."), timeOrNow(action.ExecutedAt)); err != nil {
					return nil, err
				}
			case remediationdomain.ApprovalFailed:
				if err := value.Approve(nonEmpty(action.ApprovedBy, "system"), timeOrNow(action.ApprovedAt)); err != nil {
					return nil, err
				}
				if err := value.MarkFailed(nonEmpty(action.Result, "Execution failed."), timeOrNow(action.ExecutedAt)); err != nil {
					return nil, err
				}
			}
			actions = append(actions, value)
		}
		plan, err := remediationdomain.NewPlan(remediationdomain.NewPlanParams{
			ID:               item.ID,
			Title:            item.Title,
			Risk:             item.Risk,
			BlastRadius:      item.BlastRadius,
			Steps:            item.Steps,
			Rollback:         item.Rollback,
			RequiresApproval: item.RequiresApproval,
			Actions:          actions,
		})
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

func nonEmpty(value string, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func timeOrNow(value *time.Time) time.Time {
	if value != nil {
		return *value
	}
	return time.Now().UTC()
}
