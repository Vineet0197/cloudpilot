package demo

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type HypothesisRanker struct{}

var _ outbound.HypothesisRanker = (*HypothesisRanker)(nil)

func NewHypothesisRanker() *HypothesisRanker {
	return &HypothesisRanker{}
}

func (r *HypothesisRanker) Rank(context.Context, outbound.HypothesisRankingRequest) ([]investigation.Hypothesis, error) {
	primary, err := investigation.NewHypothesis(investigation.NewHypothesisParams{
		ID:                    "hyp-rollout-regression",
		Statement:             "The incident is most likely caused by a recent rollout or configuration regression affecting a downstream dependency.",
		Confidence:            0.91,
		SupportingEvidenceIDs: []investigation.EvidenceID{"ev-k8s-rollout", "ev-logs-errors", "ev-metrics-error-rate"},
	})
	if err != nil {
		return nil, err
	}
	secondary, err := investigation.NewHypothesis(investigation.NewHypothesisParams{
		ID:                    "hyp-platform-outage",
		Statement:             "A broader platform outage is possible but less likely because the evidence is concentrated on one service.",
		Confidence:            0.22,
		SupportingEvidenceIDs: []investigation.EvidenceID{"ev-metrics-error-rate"},
	})
	if err != nil {
		return nil, err
	}
	return []investigation.Hypothesis{primary, secondary}, nil
}
