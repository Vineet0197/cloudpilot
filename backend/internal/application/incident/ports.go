/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package incident

import (
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
)

type Dependencies struct {
	Repository outbound.IncidentRepository
	Clock      clock.Clock
	IDs        ids.Generator
}
