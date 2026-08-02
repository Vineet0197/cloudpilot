/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package incident

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	incidentapp "github.com/Vineet0197/cloudpilot/internal/application/incident"
	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
	"github.com/gin-gonic/gin"
)

func TestCreateReturnsBadRequestForInvalidJSON(t *testing.T) {
	router := incidentTestRouter(fakeUseCase{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/incidents", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetMapsNotFoundTo404(t *testing.T) {
	router := incidentTestRouter(fakeUseCase{getErr: sharederrors.ErrNotFound})
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/incidents/missing", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestUpdateSeverityMapsInvalidCommandTo400(t *testing.T) {
	router := incidentTestRouter(fakeUseCase{updateErr: errors.Join(incidentapp.ErrInvalidCommand, errors.New("actor is required"))})
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/incidents/inc-1/severity", bytes.NewBufferString(`{"severity":"SEV1"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func incidentTestRouter(useCase inbound.IncidentUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewHandler(useCase).Register(router)
	return router
}

type fakeUseCase struct {
	getErr    error
	updateErr error
}

func (f fakeUseCase) CreateIncident(context.Context, inbound.CreateIncidentCommand) (*incidentdomain.Incident, error) {
	return nil, nil
}

func (f fakeUseCase) GetIncident(context.Context, inbound.GetIncidentQuery) (*incidentdomain.Incident, error) {
	return nil, f.getErr
}

func (f fakeUseCase) ListIncidents(context.Context, inbound.ListIncidentsQuery) ([]*incidentdomain.Incident, error) {
	return nil, nil
}

func (f fakeUseCase) UpdateIncidentSeverity(context.Context, inbound.UpdateIncidentSeverityCommand) (*incidentdomain.Incident, error) {
	return nil, f.updateErr
}

func (f fakeUseCase) CloseIncident(context.Context, inbound.CloseIncidentCommand) (*incidentdomain.Incident, error) {
	return nil, nil
}

func (f fakeUseCase) ReopenIncident(context.Context, inbound.ReopenIncidentCommand) (*incidentdomain.Incident, error) {
	return nil, nil
}
