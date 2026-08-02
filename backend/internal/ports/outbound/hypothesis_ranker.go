/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package outbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	packdomain "github.com/Vineet0197/cloudpilot/internal/domain/pack"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type HypothesisRanker interface {
	Rank(ctx context.Context, request HypothesisRankingRequest) ([]investigation.Hypothesis, error)
}

type HypothesisRankingRequest struct {
	Incident      *incident.Incident
	Investigation *investigation.Investigation
	Service       *servicedomain.Profile
	Packs         []*packdomain.Pack
	Evidence      []investigation.Evidence
}
