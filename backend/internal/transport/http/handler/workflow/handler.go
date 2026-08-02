/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package workflow

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	workflowdomain "github.com/Vineet0197/cloudpilot/internal/domain/workflow"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/dto"
	transporthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	useCase inbound.WorkflowUseCase
}

func NewHandler(useCase inbound.WorkflowUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Register(router gin.IRoutes) {
	router.POST("/api/v1/investigations/:id/run", h.StartRun)
	router.GET("/api/v1/investigations/:id/run", h.GetLatestRun)
	router.GET("/api/v1/investigations/:id/events", h.Events)
}

func (h *Handler) StartRun(c *gin.Context) {
	var req dto.ActorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		transporthandler.HandleBadRequest(c, err.Error())
		return
	}
	run, err := h.useCase.StartInvestigationRun(c.Request.Context(), req.ToStartInvestigationRunCommand(c.Param("id")))
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.Accepted(c, dto.NewWorkflowRunResponse(run))
}

func (h *Handler) GetLatestRun(c *gin.Context) {
	run, err := h.useCase.GetLatestRun(c.Request.Context(), inbound.GetWorkflowRunQuery{
		InvestigationID: investigationdomain.ID(c.Param("id")),
	})
	if err != nil {
		transporthandler.HandleError(c, err)
		return
	}
	httpresponse.OK(c, dto.NewWorkflowRunResponse(run))
}

func (h *Handler) Events(c *gin.Context) {
	query := inbound.ListProgressEventsQuery{
		InvestigationID: investigationdomain.ID(c.Param("id")),
		RunID:           workflowdomain.RunID(c.Query("run_id")),
	}
	if !acceptsSSE(c.Request) {
		events, err := h.useCase.ListProgressEvents(c.Request.Context(), query)
		if err != nil {
			transporthandler.HandleError(c, err)
			return
		}
		httpresponse.OK(c, dto.NewWorkflowEventResponses(events))
		return
	}
	h.streamEvents(c, query)
}

func (h *Handler) streamEvents(c *gin.Context, query inbound.ListProgressEventsQuery) {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	existing, err := h.useCase.ListProgressEvents(c.Request.Context(), query)
	if err != nil {
		writeSSE(c, "error", map[string]string{"message": err.Error()})
		return
	}
	for _, event := range existing {
		writeSSE(c, "progress", dto.NewWorkflowEventResponse(event))
		if isTerminal(event) {
			return
		}
	}

	events, unsubscribe, err := h.useCase.SubscribeProgressEvents(c.Request.Context(), query)
	if err != nil {
		writeSSE(c, "error", map[string]string{"message": err.Error()})
		return
	}
	defer unsubscribe()
	notify := c.Writer.CloseNotify()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-notify:
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			writeSSE(c, "progress", dto.NewWorkflowEventResponse(event))
			if isTerminal(event) {
				return
			}
		}
	}
}

func acceptsSSE(req *http.Request) bool {
	return strings.Contains(req.Header.Get("Accept"), "text/event-stream")
}

func writeSSE(c *gin.Context, event string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(c.Writer, "event: %s\n", event)
	_, _ = fmt.Fprintf(c.Writer, "data: %s\n\n", data)
	c.Writer.Flush()
}

func isTerminal(event workflowdomain.ProgressEvent) bool {
	return event.Step() == workflowdomain.StepWorkflowCompleted || event.Step() == workflowdomain.StepWorkflowFailed
}
