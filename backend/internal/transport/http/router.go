/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package http

import (
	"net/http"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	"github.com/gin-gonic/gin"
)

func NewRouter(
	cfg *config.Config,
	log logger.Logger,
	authenticator inbound.AuthUseCase,
	handlers []handler.Registrar,
) http.Handler {

	router := gin.New()

	registerMiddleware(router, cfg, log, authenticator)

	for _, h := range handlers {
		h.Register(router)
	}

	return router
}
