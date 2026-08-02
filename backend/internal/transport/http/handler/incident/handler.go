/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package incident

import (
	"strconv"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/dto"
	transporthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase inbound.IncidentUseCase
}

func NewHandler(useCase inbound.IncidentUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Register(router gin.IRoutes) {
	router.POST("/api/v1/incidents", h.Create)
	router.GET("/api/v1/incidents", h.List)
	router.GET("/api/v1/incidents/:id", h.Get)
	router.PATCH("/api/v1/incidents/:id/severity", h.UpdateSeverity)
	router.POST("/api/v1/incidents/:id/close", h.Close)
	router.POST("/api/v1/incidents/:id/reopen", h.Reopen)
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.CreateIncidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}

	created, err := h.useCase.CreateIncident(c.Request.Context(), req.ToCommand())
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.Created(c, dto.NewIncidentResponse(created))
}

func (h *Handler) Get(c *gin.Context) {
	found, err := h.useCase.GetIncident(c.Request.Context(), inbound.GetIncidentQuery{
		ID: incidentdomain.ID(c.Param("id")),
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewIncidentResponse(found))
}

func (h *Handler) List(c *gin.Context) {
	limit, offset, err := pagination(c)
	if err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	items, err := h.useCase.ListIncidents(c.Request.Context(), inbound.ListIncidentsQuery{
		ServiceID:   incidentdomain.ServiceID(c.Query("service_id")),
		Environment: incidentdomain.Environment(c.Query("environment")),
		Severity:    incidentdomain.Severity(c.Query("severity")),
		Status:      incidentdomain.Status(c.Query("status")),
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewIncidentResponses(items))
}

func (h *Handler) UpdateSeverity(c *gin.Context) {
	var req dto.UpdateIncidentSeverityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	updated, err := h.useCase.UpdateIncidentSeverity(c.Request.Context(), req.ToCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewIncidentResponse(updated))
}

func (h *Handler) Close(c *gin.Context) {
	var req dto.StateChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	updated, err := h.useCase.CloseIncident(c.Request.Context(), req.ToCloseIncidentCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewIncidentResponse(updated))
}

func (h *Handler) Reopen(c *gin.Context) {
	var req dto.StateChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	updated, err := h.useCase.ReopenIncident(c.Request.Context(), req.ToReopenIncidentCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewIncidentResponse(updated))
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
