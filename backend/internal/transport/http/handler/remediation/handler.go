/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package remediation

import (
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/dto"
	transporthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase inbound.RemediationUseCase
}

func NewHandler(useCase inbound.RemediationUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Register(router gin.IRoutes) {
	router.GET("/api/v1/investigations/:id/remediations", h.List)
	router.POST("/api/v1/investigations/:id/remediations", h.Propose)
	router.POST("/api/v1/remediation-actions/:id/approve", h.Approve)
	router.POST("/api/v1/remediation-actions/:id/reject", h.Reject)
	router.POST("/api/v1/remediation-actions/:id/dry-run", h.DryRun)
	router.POST("/api/v1/remediation-actions/:id/execute", h.Execute)
}

func (h *Handler) List(c *gin.Context) {
	plans, err := h.useCase.ListRemediations(c.Request.Context(), inbound.ListRemediationsQuery{
		InvestigationID: investigationdomain.ID(c.Param("id")),
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewPlanResponses(plans))
}

func (h *Handler) Propose(c *gin.Context) {
	var req dto.ActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	plans, err := h.useCase.ProposeRemediation(c.Request.Context(), req.ToProposeRemediationCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.Created(c, dto.NewPlanResponses(plans))
}

func (h *Handler) Approve(c *gin.Context) {
	var req dto.ActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	action, err := h.useCase.ApproveAction(c.Request.Context(), req.ToApproveActionCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewActionResponse(action))
}

func (h *Handler) Reject(c *gin.Context) {
	var req dto.RejectActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	action, err := h.useCase.RejectAction(c.Request.Context(), req.ToRejectActionCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewActionResponse(action))
}

func (h *Handler) DryRun(c *gin.Context) {
	var req dto.ActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	result, err := h.useCase.DryRunAction(c.Request.Context(), req.ToDryRunActionCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewActionResultResponse(result))
}

func (h *Handler) Execute(c *gin.Context) {
	var req dto.ActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	result, err := h.useCase.ExecuteAction(c.Request.Context(), req.ToExecuteActionCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewActionResultResponse(result))
}
