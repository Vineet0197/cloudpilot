/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
	"github.com/gin-gonic/gin"
)

type CORSOptions struct {
	Enabled          bool
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAgeSeconds    int
}

func CORS(options CORSOptions) gin.HandlerFunc {
	allowedOrigins := toSet(options.AllowedOrigins)
	allowAnyOrigin := len(allowedOrigins) == 0 || hasAllowedOrigin(allowedOrigins, "*")
	allowedMethods := joinOrDefault(options.AllowedMethods, "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	allowedHeaders := joinOrDefault(options.AllowedHeaders, "Authorization, Content-Type, X-Request-ID, X-Actor")
	exposedHeaders := strings.Join(validation.CleanStrings(options.ExposedHeaders), ", ")

	return func(c *gin.Context) {
		if !options.Enabled {
			c.Next()
			return
		}

		origin := validation.CleanString(c.GetHeader("Origin"))
		if origin != "" && (allowAnyOrigin || hasAllowedOrigin(allowedOrigins, origin)) {
			if allowAnyOrigin && !options.AllowCredentials {
				c.Header("Access-Control-Allow-Origin", "*")
			} else {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			}
		}

		c.Header("Access-Control-Allow-Methods", allowedMethods)
		c.Header("Access-Control-Allow-Headers", allowedHeaders)
		if exposedHeaders != "" {
			c.Header("Access-Control-Expose-Headers", exposedHeaders)
		}
		if options.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		if options.MaxAgeSeconds > 0 {
			c.Header("Access-Control-Max-Age", strconv.Itoa(options.MaxAgeSeconds))
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func toSet(values []string) map[string]struct{} {
	result := map[string]struct{}{}
	for _, value := range validation.CleanStrings(values) {
		result[value] = struct{}{}
	}
	return result
}

func hasAllowedOrigin(allowed map[string]struct{}, origin string) bool {
	_, ok := allowed[origin]
	return ok
}

func joinOrDefault(values []string, fallback string) string {
	cleaned := validation.CleanStrings(values)
	if len(cleaned) == 0 {
		return fallback
	}
	return strings.Join(cleaned, ", ")
}
