/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package middleware

import (
	"time"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	requestcontext "github.com/Vineet0197/cloudpilot/internal/shared/requestcontext"
	"github.com/gin-gonic/gin"
)

func Logging(log logger.Logger) gin.HandlerFunc {
	httpLogger := log.Named(logger.ComponentHTTP)

	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		requestID, _ := requestcontext.RequestIDFromContext(c.Request.Context())
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		httpLogger.Info(
			"http request completed",
			logger.RequestID(requestID),
			logger.Method(c.Request.Method),
			logger.Path(path),
			logger.Status(c.Writer.Status()),
			logger.Latency(time.Since(start)),
			logger.ClientIP(c.ClientIP()),
		)
	}
}
