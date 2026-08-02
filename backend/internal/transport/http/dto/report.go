/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package dto

import (
	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
)

func NewBuildIncidentReportQuery(incidentID string, investigationID string, format string, actor string) inbound.BuildIncidentReportQuery {
	return inbound.BuildIncidentReportQuery{
		IncidentID:      incidentdomain.ID(incidentID),
		InvestigationID: investigationdomain.ID(investigationID),
		Format:          inbound.ReportFormat(format),
		Actor:           actor,
	}
}

type ReportResponse struct {
	IncidentID      incidentdomain.ID      `json:"incident_id"`
	InvestigationID investigationdomain.ID `json:"investigation_id"`
	Format          inbound.ReportFormat   `json:"format"`
	Content         string                 `json:"content"`
	ContentType     string                 `json:"content_type"`
	FileName        string                 `json:"file_name"`
}

func NewReportResponse(report inbound.Report) ReportResponse {
	return ReportResponse{
		IncidentID:      report.IncidentID,
		InvestigationID: report.InvestigationID,
		Format:          report.Format,
		Content:         report.Content,
		ContentType:     report.ContentType,
		FileName:        report.FileName,
	}
}
