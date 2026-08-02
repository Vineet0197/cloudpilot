/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package outbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/domain/service"
)

type WorkloadReader interface {
	ReadWorkloads(ctx context.Context, profile *service.Profile) ([]investigation.Evidence, error)
}
