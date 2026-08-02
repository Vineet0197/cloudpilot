/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package middleware

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	requestcontext "github.com/Vineet0197/cloudpilot/internal/shared/requestcontext"
	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
	httpresponse "github.com/Vineet0197/cloudpilot/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

type AuthOptions struct {
	Enabled         bool
	APIKeys         []string
	HeaderName      string
	PrincipalHeader string
	Authenticator   inbound.AuthUseCase
	PublicPaths     []string
}

func Authentication(options AuthOptions) gin.HandlerFunc {
	allowedKeys := validation.CleanStrings(options.APIKeys)
	headerName := validation.CleanString(options.HeaderName)
	if headerName == "" {
		headerName = "Authorization"
	}
	principalHeader := validation.CleanString(options.PrincipalHeader)
	if principalHeader == "" {
		principalHeader = "X-Actor"
	}

	return func(c *gin.Context) {
		if !options.Enabled {
			c.Next()
			return
		}
		if isPublicPath(c.Request.URL.Path, options.PublicPaths) {
			c.Next()
			return
		}
		if len(allowedKeys) == 0 {
			if options.Authenticator == nil {
				abortUnauthorized(c, "API authentication is enabled but no authenticator is configured.")
				return
			}
		}

		token := extractToken(c.GetHeader(headerName))
		if token == "" {
			abortUnauthorized(c, "A valid API key is required.")
			return
		}

		if principal, ok := authenticateDynamic(c.Request.Context(), options.Authenticator, token); ok {
			c.Request = c.Request.WithContext(withPrincipal(c.Request.Context(), principal))
			c.Next()
			return
		}
		if !containsAPIKey(allowedKeys, token) {
			abortUnauthorized(c, "A valid API key is required.")
			return
		}

		actor := validation.CleanString(c.GetHeader(principalHeader))
		if actor != "" {
			c.Request = c.Request.WithContext(requestcontext.WithUserID(c.Request.Context(), actor))
		}

		c.Next()
	}
}

func RequireRoles(roles ...userdomain.Role) gin.HandlerFunc {
	allowed := map[userdomain.Role]struct{}{}
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c *gin.Context) {
		principal, ok := PrincipalFromContext(c.Request.Context())
		if !ok {
			abortUnauthorized(c, "Authentication is required.")
			return
		}
		if _, ok := allowed[principal.Role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, httpresponse.Response{
				Success: false,
				Error:   &httpresponse.Error{Code: "FORBIDDEN", Message: "You are not authorized to perform this action."},
			})
			return
		}
		c.Next()
	}
}

func extractToken(value string) string {
	value = validation.CleanString(value)
	if strings.HasPrefix(strings.ToLower(value), "bearer ") {
		return validation.CleanString(value[len("bearer "):])
	}
	return value
}

func containsAPIKey(allowedKeys []string, candidate string) bool {
	for _, key := range allowedKeys {
		if subtle.ConstantTimeCompare([]byte(key), []byte(candidate)) == 1 {
			return true
		}
	}
	return false
}

func authenticateDynamic(ctx context.Context, authenticator inbound.AuthUseCase, token string) (*inbound.Principal, bool) {
	if authenticator == nil {
		return nil, false
	}
	principal, err := authenticator.AuthenticateAPIKey(ctx, token)
	return principal, err == nil
}

func isPublicPath(path string, publicPaths []string) bool {
	for _, publicPath := range publicPaths {
		if path == publicPath {
			return true
		}
	}
	return false
}

type principalContextKey struct{}

func withPrincipal(ctx context.Context, principal *inbound.Principal) context.Context {
	ctx = requestcontext.WithUserID(ctx, principal.Email)
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (*inbound.Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(*inbound.Principal)
	return principal, ok
}

func abortUnauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, httpresponse.Response{
		Success: false,
		Error: &httpresponse.Error{
			Code:    "UNAUTHORIZED",
			Message: message,
		},
	})
}
