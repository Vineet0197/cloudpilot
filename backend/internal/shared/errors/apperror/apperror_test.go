/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package apperror

import (
	"fmt"
	"net/http"
	"testing"

	incidentapp "github.com/Vineet0197/cloudpilot/internal/application/incident"
	remediationapp "github.com/Vineet0197/cloudpilot/internal/application/remediation"
	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/registry"
)

func TestFromErrorMapsKnownErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "invalid command",
			err:        fmt.Errorf("%w: actor is required", incidentapp.ErrInvalidCommand),
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeBadRequest,
		},
		{
			name:       "not found",
			err:        registry.ErrNotFound,
			wantStatus: http.StatusNotFound,
			wantCode:   CodeNotFound,
		},
		{
			name:       "transition conflict",
			err:        incidentdomain.ErrInvalidTransition,
			wantStatus: http.StatusConflict,
			wantCode:   CodeConflict,
		},
		{
			name:       "policy denied",
			err:        remediationapp.ErrPolicyDenied,
			wantStatus: http.StatusForbidden,
			wantCode:   CodeForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FromError(tt.err)
			if got.Status != tt.wantStatus || got.Code != tt.wantCode {
				t.Fatalf("FromError() = (%d, %s), want (%d, %s)", got.Status, got.Code, tt.wantStatus, tt.wantCode)
			}
		})
	}
}
