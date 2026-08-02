/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package service

import (
	"strconv"

	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/dto"
	transporthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	httpmiddleware "github.com/Vineet0197/cloudpilot/internal/transport/http/middleware"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase inbound.ServiceUseCase
}

func NewHandler(useCase inbound.ServiceUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Register(router gin.IRoutes) {
	router.POST("/api/v1/services", h.Create)
	router.GET("/api/v1/services", h.List)
	router.GET("/api/v1/services/:id", h.Get)
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.CreateServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	principal, _ := httpmiddleware.PrincipalFromContext(c.Request.Context())
	created, err := h.useCase.RegisterService(c.Request.Context(), req.ToCommand(principal))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.Created(c, dto.NewServiceResponse(created))
}

func (h *Handler) List(c *gin.Context) {
	limit, offset, err := pagination(c)
	if err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	principal, _ := httpmiddleware.PrincipalFromContext(c.Request.Context())
	items, err := h.useCase.ListServices(c.Request.Context(), inbound.ListServicesQuery{
		Principal:   principal,
		Environment: servicedomain.Environment(c.Query("environment")),
		Namespace:   c.Query("namespace"),
		PackID:      c.Query("pack_id"),
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewServiceResponses(items))
}

func (h *Handler) Get(c *gin.Context) {
	principal, _ := httpmiddleware.PrincipalFromContext(c.Request.Context())
	found, err := h.useCase.GetService(c.Request.Context(), inbound.GetServiceQuery{
		Principal: principal,
		ID:        servicedomain.ID(c.Param("id")),
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewServiceResponse(found))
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
