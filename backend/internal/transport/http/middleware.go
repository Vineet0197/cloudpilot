/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package http

import (
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	httpmiddleware "github.com/Vineet0197/cloudpilot/internal/transport/http/middleware"
	"github.com/gin-gonic/gin"
)

func registerMiddleware(router *gin.Engine, cfg *config.Config, log logger.Logger, authenticator inbound.AuthUseCase) {
	router.Use(
		httpmiddleware.Recovery(log),
		httpmiddleware.RequestID(),
		httpmiddleware.CORS(httpmiddleware.CORSOptions{
			Enabled:          cfg.HTTP.CORS.Enabled,
			AllowedOrigins:   cfg.HTTP.CORS.AllowedOrigins,
			AllowedMethods:   cfg.HTTP.CORS.AllowedMethods,
			AllowedHeaders:   cfg.HTTP.CORS.AllowedHeaders,
			ExposedHeaders:   cfg.HTTP.CORS.ExposedHeaders,
			AllowCredentials: cfg.HTTP.CORS.AllowCredentials,
			MaxAgeSeconds:    cfg.HTTP.CORS.MaxAgeSeconds,
		}),
		httpmiddleware.Authentication(httpmiddleware.AuthOptions{
			Enabled:         cfg.HTTP.Auth.Enabled,
			APIKeys:         cfg.HTTP.Auth.APIKeys,
			HeaderName:      cfg.HTTP.Auth.HeaderName,
			PrincipalHeader: cfg.HTTP.Auth.PrincipalHeader,
			Authenticator:   authenticator,
			PublicPaths:     []string{"/health", "/api/v1/auth/register", "/api/v1/auth/login"},
		}),
		httpmiddleware.Logging(log),
	)
}
