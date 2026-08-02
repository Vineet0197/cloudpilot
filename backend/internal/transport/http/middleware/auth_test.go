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

func TestAuthenticationRejectsMissingToken(t *testing.T) {
	router := authTestRouter(AuthOptions{
		Enabled: true,
		APIKeys: []string{"secret"},
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthenticationAcceptsBearerTokenAndStoresActor(t *testing.T) {
	router := authTestRouter(AuthOptions{
		Enabled:         true,
		APIKeys:         []string{"secret"},
		PrincipalHeader: "X-Actor",
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("X-Actor", "alice")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func authTestRouter(options AuthOptions) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(Authentication(options))
	router.GET("/test", func(c *gin.Context) {
		if options.Enabled {
			userID, _ := requestcontext.UserIDFromContext(c.Request.Context())
			if c.GetHeader("X-Actor") != "" && userID == "" {
				c.Status(http.StatusInternalServerError)
				return
			}
		}
		c.Status(http.StatusNoContent)
	})
	return router
}
