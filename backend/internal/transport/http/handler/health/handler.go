/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package health

import (
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	config *config.Config
}

func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		config: cfg,
	}
}

func (h *Handler) Register(router gin.IRoutes) {
	router.GET("/health", h.Get)
}

func (h *Handler) Get(c *gin.Context) {
	resp := Response{
		Status:      "UP",
		Version:     h.config.App.Version,
		Environment: h.config.App.Environment,
	}

	httpresponse.OK(c, resp)
}
