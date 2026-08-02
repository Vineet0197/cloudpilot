/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package report

import (
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/dto"
	transporthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase inbound.ReportUseCase
}

func NewHandler(useCase inbound.ReportUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Register(router gin.IRoutes) {
	router.GET("/api/v1/reports/incident", h.BuildIncidentReport)
}

func (h *Handler) BuildIncidentReport(c *gin.Context) {
	report, err := h.useCase.BuildIncidentReport(
		c.Request.Context(),
		dto.NewBuildIncidentReportQuery(
			c.Query("incident_id"),
			c.Query("investigation_id"),
			c.DefaultQuery("format", string(inbound.ReportFormatMarkdown)),
			c.Query("actor"),
		),
	)
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewReportResponse(report))
}
