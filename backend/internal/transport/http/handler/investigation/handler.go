/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package investigation

import (
	"strconv"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/dto"
	transporthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase inbound.InvestigationUseCase
}

func NewHandler(useCase inbound.InvestigationUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Register(router gin.IRoutes) {
	router.GET("/api/v1/incident-investigations/:incident_id", h.GetByIncident)
	router.POST("/api/v1/investigations", h.Start)
	router.GET("/api/v1/investigations", h.List)
	router.GET("/api/v1/investigations/:id", h.Get)
	router.POST("/api/v1/investigations/:id/evidence", h.CollectEvidence)
	router.POST("/api/v1/investigations/:id/hypotheses/rank", h.RankHypotheses)
}

func (h *Handler) Start(c *gin.Context) {
	var req dto.StartInvestigationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	created, err := h.useCase.StartInvestigation(c.Request.Context(), req.ToCommand())
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.Created(c, dto.NewInvestigationResponse(created))
}

func (h *Handler) Get(c *gin.Context) {
	found, err := h.useCase.GetInvestigation(c.Request.Context(), inbound.GetInvestigationQuery{
		ID: investigationdomain.ID(c.Param("id")),
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewInvestigationResponse(found))
}

func (h *Handler) GetByIncident(c *gin.Context) {
	found, err := h.useCase.GetInvestigationByIncident(c.Request.Context(), inbound.GetInvestigationByIncidentQuery{
		IncidentID: incidentdomain.ID(c.Param("incident_id")),
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewInvestigationResponse(found))
}

func (h *Handler) List(c *gin.Context) {
	limit, offset, err := pagination(c)
	if err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	items, err := h.useCase.ListInvestigations(c.Request.Context(), inbound.ListInvestigationsQuery{
		IncidentID:  incidentdomain.ID(c.Query("incident_id")),
		ServiceID:   incidentdomain.ServiceID(c.Query("service_id")),
		Environment: incidentdomain.Environment(c.Query("environment")),
		Status:      investigationdomain.Status(c.Query("status")),
		PackID:      investigationdomain.PackID(c.Query("pack_id")),
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewInvestigationResponses(items))
}

func (h *Handler) CollectEvidence(c *gin.Context) {
	var req dto.ActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	updated, err := h.useCase.CollectEvidence(c.Request.Context(), req.ToCollectEvidenceCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewInvestigationResponse(updated))
}

func (h *Handler) RankHypotheses(c *gin.Context) {
	var req dto.ActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	updated, err := h.useCase.RankHypotheses(c.Request.Context(), req.ToRankHypothesesCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewInvestigationResponse(updated))
}

func pagination(c *gin.Context) (int, int, error) {
	limit, err := optionalInt(c.Query("limit"))
	if err != nil {
		return 0, 0, err
	}
	offset, err := optionalInt(c.Query("offset"))
	if err != nil {
		return 0, 0, err
	}
	return limit, offset, nil
}

func optionalInt(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	return strconv.Atoi(value)
}
