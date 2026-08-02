/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	requestcontext "github.com/Vineet0197/cloudpilot/internal/shared/requestcontext"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Recovery(log logger.Logger) gin.HandlerFunc {
	httpLogger := log.Named(logger.ComponentHTTP)

	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				requestID, _ := requestcontext.RequestIDFromContext(c.Request.Context())

				httpLogger.Error(
					"http request panic recovered",
					logger.RequestID(requestID),
					zap.Any("panic", r),
					zap.ByteString("stacktrace", debug.Stack()),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, httpresponse.Response{
					Success: false,
					Error: &httpresponse.Error{
						Code:    "INTERNAL_SERVER_ERROR",
						Message: "An unexpected error occurred.",
					},
				})
			}
		}()
		c.Next()
	}
}
