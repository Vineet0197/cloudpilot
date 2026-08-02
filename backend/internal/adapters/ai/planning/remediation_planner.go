/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package planning

import (
	"context"
	"fmt"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/adapters/ai/common"
	"github.com/Vineet0197/cloudpilot/internal/domain/remediation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type RemediationPlanner struct {
	generator common.JSONGenerator
}

var _ outbound.RemediationPlanner = (*RemediationPlanner)(nil)

func NewRemediationPlanner(generator common.JSONGenerator) *RemediationPlanner {
	return &RemediationPlanner{generator: generator}
}

func (p *RemediationPlanner) Plan(ctx context.Context, request outbound.RemediationPlanningRequest) ([]*remediation.Plan, error) {
	input, err := investigationContextForPlanning(request)
	if err != nil {
		return nil, err
	}
	var generated remediationResponse
	if err := p.generator.GenerateJSON(ctx, common.JSONRequest{
		Instructions: remediationInstructions,
		Input:        input,
		Name:         "cloudpilot_remediation_plans",
		Description:  "Safe human-reviewable remediation plans for CloudPilot.",
		Schema:       remediationSchema(),
	}, &generated); err != nil {
		return nil, err
	}
	plans := make([]*remediation.Plan, 0, len(generated.Plans))
	for planIndex, item := range generated.Plans {
		planID := remediation.ID(strings.TrimSpace(item.ID))
		if planID == "" {
			planID = remediation.ID(fmt.Sprintf("rem-ai-%d", planIndex+1))
		}
		actions := make([]remediation.Action, 0, len(item.Actions))
		for actionIndex, generatedAction := range item.Actions {
			actionID := remediation.ActionID(strings.TrimSpace(generatedAction.ID))
			if actionID == "" {
				actionID = remediation.ActionID(fmt.Sprintf("act-ai-%d-%d", planIndex+1, actionIndex+1))
			}
			action, err := remediation.NewAction(remediation.NewActionParams{
				ID:            actionID,
				RemediationID: planID,
				Type:          remediation.ActionType(generatedAction.Type),
				Target:        generatedAction.Target,
				Payload:       generatedAction.Payload,
				DryRunResult:  generatedAction.DryRunResult,
			})
			if err != nil {
				return nil, err
			}
			actions = append(actions, action)
		}
		plan, err := remediation.NewPlan(remediation.NewPlanParams{
			ID:               planID,
			Title:            item.Title,
			Risk:             remediation.Risk(item.Risk),
			BlastRadius:      item.BlastRadius,
			Steps:            item.Steps,
			Rollback:         item.Rollback,
			RequiresApproval: true,
			Actions:          actions,
		})
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	if len(plans) == 0 {
		return nil, fmt.Errorf("%w: no remediation plans returned", common.ErrModelResponse)
	}
	return plans, nil
}

const remediationInstructions = `You are CloudPilot's production remediation planner.
Generate safe, reviewable operations remediation plans from the supplied incident, service, evidence, and hypotheses.
Rules:
- Use only supplied context. Do not invent internal service architecture or private implementation details.
- Every plan must require human approval.
- Prefer low-risk diagnostic or rollback-preparation actions before any execution action.
- Actions must be one of: runbook, gitops_patch, kubernetes, dry_run.
- Do not produce destructive commands. Payloads must describe intent and guardrails, not secrets.
- Include dry-run expectations and rollback instructions.
- If confidence is low or evidence is incomplete, recommend verification and observation rather than mutation.`

type remediationResponse struct {
	Plans []generatedPlan `json:"plans"`
}

type generatedPlan struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Risk        string            `json:"risk"`
	BlastRadius string            `json:"blast_radius"`
	Steps       []string          `json:"steps"`
	Rollback    string            `json:"rollback"`
	Actions     []generatedAction `json:"actions"`
}

type generatedAction struct {
	ID           string         `json:"id"`
	Type         string         `json:"type"`
	Target       string         `json:"target"`
	Payload      map[string]any `json:"payload"`
	DryRunResult string         `json:"dry_run_result"`
}

func remediationSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"plans"},
		"properties": map[string]any{
			"plans": map[string]any{
				"type":     "array",
				"minItems": 1,
				"maxItems": 3,
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"id", "title", "risk", "blast_radius", "steps", "rollback", "actions"},
					"properties": map[string]any{
						"id":           map[string]any{"type": "string"},
						"title":        map[string]any{"type": "string"},
						"risk":         map[string]any{"type": "string", "enum": []string{"low", "medium", "high"}},
						"blast_radius": map[string]any{"type": "string"},
						"steps":        map[string]any{"type": "array", "minItems": 1, "items": map[string]any{"type": "string"}},
						"rollback":     map[string]any{"type": "string"},
						"actions": map[string]any{
							"type":     "array",
							"minItems": 1,
							"maxItems": 5,
							"items": map[string]any{
								"type":                 "object",
								"additionalProperties": false,
								"required":             []string{"id", "type", "target", "payload", "dry_run_result"},
								"properties": map[string]any{
									"id":             map[string]any{"type": "string"},
									"type":           map[string]any{"type": "string", "enum": []string{"runbook", "gitops_patch", "kubernetes", "dry_run"}},
									"target":         map[string]any{"type": "string"},
									"payload":        map[string]any{"type": "object"},
									"dry_run_result": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
		},
	}
}
