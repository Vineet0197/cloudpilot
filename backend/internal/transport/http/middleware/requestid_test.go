/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	requestcontext "github.com/Vineet0197/cloudpilot/internal/shared/requestcontext"
	"github.com/gin-gonic/gin"
)

func TestRequestIDUsesExistingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestID())
	router.GET("/test", func(c *gin.Context) {
		requestID, ok := requestcontext.RequestIDFromContext(c.Request.Context())
		if !ok || requestID != "req-123" {
			t.Fatalf("request id = %q, want req-123", requestID)
		}
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(RequestIDHeader, " req-123 ")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if got := rec.Header().Get(RequestIDHeader); got != "req-123" {
		t.Fatalf("%s = %q, want req-123", RequestIDHeader, got)
	}
}
