/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package inbound

import (
	"context"

	"github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
)

type ReportUseCase interface {
	BuildIncidentReport(ctx context.Context, query BuildIncidentReportQuery) (Report, error)
}

type BuildIncidentReportQuery struct {
	IncidentID      incident.ID
	InvestigationID investigation.ID
	Format          ReportFormat
	Actor           string
}

type ReportFormat string

const (
	ReportFormatMarkdown ReportFormat = "markdown"
	ReportFormatJSON     ReportFormat = "json"
)

type Report struct {
	IncidentID      incident.ID
	InvestigationID investigation.ID
	Format          ReportFormat
	Content         string
	ContentType     string
	FileName        string
}

func (f ReportFormat) IsValid() bool {
	switch f {
	case ReportFormatMarkdown, ReportFormatJSON:
		return true
	default:
		return false
	}
}
