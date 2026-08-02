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
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type HypothesisRanker struct {
	generator common.JSONGenerator
}

var _ outbound.HypothesisRanker = (*HypothesisRanker)(nil)

func NewHypothesisRanker(generator common.JSONGenerator) *HypothesisRanker {
	return &HypothesisRanker{generator: generator}
}

func (r *HypothesisRanker) Rank(ctx context.Context, request outbound.HypothesisRankingRequest) ([]investigation.Hypothesis, error) {
	input, err := investigationContextForRanking(request)
	if err != nil {
		return nil, err
	}
	var generated hypothesisResponse
	if err := r.generator.GenerateJSON(ctx, common.JSONRequest{
		Instructions: hypothesisInstructions,
		Input:        input,
		Name:         "cloudpilot_hypotheses",
		Description:  "Evidence-grounded incident hypotheses for CloudPilot.",
		Schema:       hypothesisSchema(),
	}, &generated); err != nil {
		return nil, err
	}
	allowedEvidence := evidenceIDSet(request.Evidence)
	hypotheses := make([]investigation.Hypothesis, 0, len(generated.Hypotheses))
	for index, item := range generated.Hypotheses {
		id := investigation.HypothesisID(strings.TrimSpace(item.ID))
		if id == "" {
			id = investigation.HypothesisID(fmt.Sprintf("hyp-ai-%d", index+1))
		}
		hypothesis, err := investigation.NewHypothesis(investigation.NewHypothesisParams{
			ID:                       id,
			Statement:                item.Statement,
			Confidence:               investigation.Confidence(item.Confidence),
			SupportingEvidenceIDs:    filterEvidenceIDs(item.SupportingEvidenceIDs, allowedEvidence),
			ContradictingEvidenceIDs: filterEvidenceIDs(item.ContradictingEvidenceIDs, allowedEvidence),
		})
		if err != nil {
			return nil, err
		}
		hypotheses = append(hypotheses, hypothesis)
	}
	if len(hypotheses) == 0 {
		return nil, fmt.Errorf("%w: no hypotheses returned", common.ErrModelResponse)
	}
	return hypotheses, nil
}

const hypothesisInstructions = `You are CloudPilot's production incident hypothesis ranker.
Generate concise, evidence-grounded operational hypotheses.
Rules:
- Use only the supplied incident, service, and evidence context.
- Do not invent internal architecture, owners, clusters, namespaces, metrics, logs, or changes.
- Reference only evidence IDs present in the input.
- Confidence must be calibrated between 0 and 1.
- Prefer 2-4 hypotheses ordered from most likely to least likely.
- If evidence is weak or a collector failed, say that explicitly and lower confidence.`

type hypothesisResponse struct {
	Hypotheses []generatedHypothesis `json:"hypotheses"`
}

type generatedHypothesis struct {
	ID                       string   `json:"id"`
	Statement                string   `json:"statement"`
	Confidence               float64  `json:"confidence"`
	SupportingEvidenceIDs    []string `json:"supporting_evidence_ids"`
	ContradictingEvidenceIDs []string `json:"contradicting_evidence_ids"`
}

func hypothesisSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"hypotheses"},
		"properties": map[string]any{
			"hypotheses": map[string]any{
				"type":     "array",
				"minItems": 1,
				"maxItems": 4,
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"id", "statement", "confidence", "supporting_evidence_ids", "contradicting_evidence_ids"},
					"properties": map[string]any{
						"id":                         map[string]any{"type": "string"},
						"statement":                  map[string]any{"type": "string"},
						"confidence":                 map[string]any{"type": "number", "minimum": 0, "maximum": 1},
						"supporting_evidence_ids":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
						"contradicting_evidence_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					},
				},
			},
		},
	}
}

func evidenceIDSet(items []investigation.Evidence) map[investigation.EvidenceID]struct{} {
	result := make(map[investigation.EvidenceID]struct{}, len(items))
	for _, item := range items {
		result[item.ID()] = struct{}{}
	}
	return result
}

func filterEvidenceIDs(values []string, allowed map[investigation.EvidenceID]struct{}) []investigation.EvidenceID {
	result := make([]investigation.EvidenceID, 0, len(values))
	for _, value := range values {
		id := investigation.EvidenceID(strings.TrimSpace(value))
		if _, ok := allowed[id]; ok {
			result = append(result, id)
		}
	}
	return result
}
