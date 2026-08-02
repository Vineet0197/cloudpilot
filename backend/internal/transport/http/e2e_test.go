/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/di"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/gin-gonic/gin"
)

func TestE2EIncidentInvestigationRemediationReportFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := newE2ETestRouter(t)

	createIncident := request(t, router, http.MethodPost, "/api/v1/incidents", map[string]any{
		"id":          "inc-e2e",
		"title":       "Checkout API errors",
		"summary":     "Error rate increased after a demo rollout.",
		"source":      "demo",
		"severity":    "SEV2",
		"service_id":  "checkout-api",
		"environment": "demo-us",
		"time_window": "last_30m",
	})
	assertStatus(t, createIncident, http.StatusCreated)
	assertDataField(t, createIncident, "id", "inc-e2e")

	startInvestigation := request(t, router, http.MethodPost, "/api/v1/investigations", map[string]any{
		"id":          "inv-e2e",
		"incident_id": "inc-e2e",
		"started_by":  "tester",
	})
	assertStatus(t, startInvestigation, http.StatusCreated)
	assertDataField(t, startInvestigation, "status", "running")

	collectEvidence := request(t, router, http.MethodPost, "/api/v1/investigations/inv-e2e/evidence", map[string]any{
		"actor": "tester",
	})
	assertStatus(t, collectEvidence, http.StatusOK)

	rankHypotheses := request(t, router, http.MethodPost, "/api/v1/investigations/inv-e2e/hypotheses/rank", map[string]any{
		"actor": "tester",
	})
	assertStatus(t, rankHypotheses, http.StatusOK)
	assertDataField(t, rankHypotheses, "status", "awaiting_approval")

	proposeRemediation := request(t, router, http.MethodPost, "/api/v1/investigations/inv-e2e/remediations", map[string]any{
		"actor": "tester",
	})
	assertStatus(t, proposeRemediation, http.StatusCreated)
	actionID := firstActionID(t, proposeRemediation)

	executeBeforeApproval := request(t, router, http.MethodPost, "/api/v1/remediation-actions/"+actionID+"/execute", map[string]any{
		"actor": "tester",
	})
	assertStatus(t, executeBeforeApproval, http.StatusConflict)

	dryRun := request(t, router, http.MethodPost, "/api/v1/remediation-actions/"+actionID+"/dry-run", map[string]any{
		"actor": "tester",
	})
	assertStatus(t, dryRun, http.StatusOK)
	assertDataField(t, dryRun, "external_id", "demo-dry-run")

	approve := request(t, router, http.MethodPost, "/api/v1/remediation-actions/"+actionID+"/approve", map[string]any{
		"actor": "tester",
	})
	assertStatus(t, approve, http.StatusOK)
	assertDataField(t, approve, "approval_status", "approved")

	execute := request(t, router, http.MethodPost, "/api/v1/remediation-actions/"+actionID+"/execute", map[string]any{
		"actor": "tester",
	})
	assertStatus(t, execute, http.StatusOK)
	assertDataField(t, execute, "status", "executed")

	report := request(t, router, http.MethodGet, "/api/v1/reports/incident?incident_id=inc-e2e&actor=tester&format=markdown", nil)
	assertStatus(t, report, http.StatusOK)
	assertDataField(t, report, "format", "markdown")
}

func TestE2EAsyncWorkflowRunPublishesProgressEvents(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := newE2ETestRouter(t)

	createIncident := request(t, router, http.MethodPost, "/api/v1/incidents", map[string]any{
		"id":          "inc-workflow-e2e",
		"title":       "Checkout API restart loop",
		"summary":     "Pods restarted repeatedly after a rollout.",
		"source":      "demo",
		"severity":    "SEV2",
		"service_id":  "checkout-api",
		"environment": "demo-us",
		"time_window": "last_30m",
	})
	assertStatus(t, createIncident, http.StatusCreated)

	startInvestigation := request(t, router, http.MethodPost, "/api/v1/investigations", map[string]any{
		"id":          "inv-workflow-e2e",
		"incident_id": "inc-workflow-e2e",
		"started_by":  "tester",
	})
	assertStatus(t, startInvestigation, http.StatusCreated)

	startRun := request(t, router, http.MethodPost, "/api/v1/investigations/inv-workflow-e2e/run", map[string]any{
		"actor": "tester",
	})
	assertStatus(t, startRun, http.StatusAccepted)
	assertDataField(t, startRun, "status", "running")

	waitForWorkflowStatus(t, router, "inv-workflow-e2e", "completed")
	events := request(t, router, http.MethodGet, "/api/v1/investigations/inv-workflow-e2e/events", nil)
	assertStatus(t, events, http.StatusOK)
	assertEventStep(t, events, "workflow_completed")
	assertEventStep(t, events, "report_ready")
}

func newE2ETestRouter(t *testing.T) http.Handler {
	t.Helper()
	cfg := &config.Config{
		App: config.AppConfig{
			Name:        "cloudpilot",
			Environment: "dev",
			Version:     "test",
		},
		Features: config.FeaturesConfig{
			AIEnabled: false,
		},
		Adapters: config.AdaptersConfig{
			Demo: config.AdapterToggleConfig{Enabled: true},
		},
		HTTP: config.HTTPConfig{
			Host: "127.0.0.1",
			Port: 18080,
			CORS: config.CORSConfig{Enabled: false},
			Auth: config.AuthConfig{Enabled: false},
		},
		Log: config.LogConfig{
			Level:  "info",
			Format: "json",
		},
		Registry: config.RegistryConfig{
			ServicesPath: filepath.Join("..", "..", "..", "configs", "services"),
			PacksPath:    filepath.Join("..", "..", "..", "configs", "packs"),
			PoliciesPath: filepath.Join("..", "..", "..", "configs", "policies"),
		},
	}
	log, err := logger.New(cfg.Log)
	if err != nil {
		t.Fatalf("logger New returned error: %v", err)
	}
	container, err := di.NewContainer(cfg, log)
	if err != nil {
		t.Fatalf("NewContainer returned error: %v", err)
	}
	return container.Server.Handler()
}

type apiResponse struct {
	Status  int             `json:"-"`
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func request(t *testing.T, router http.Handler, method string, path string, body any) apiResponse {
	t.Helper()
	var payload *bytes.Reader
	if body == nil {
		payload = bytes.NewReader(nil)
	} else {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		payload = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, payload)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	var response apiResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal response status=%d body=%s: %v", rec.Code, rec.Body.String(), err)
	}
	response.Status = rec.Code
	return response
}

func assertStatus(t *testing.T, response apiResponse, want int) {
	t.Helper()
	if response.Status != want {
		t.Fatalf("status = %d, want %d, error=%+v", response.Status, want, response.Error)
	}
}

func assertDataField(t *testing.T, response apiResponse, field string, want string) {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal(response.Data, &data); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}
	if got, _ := data[field].(string); got != want {
		t.Fatalf("data.%s = %q, want %q", field, got, want)
	}
}

func firstActionID(t *testing.T, response apiResponse) string {
	t.Helper()
	var plans []struct {
		Actions []struct {
			ID string `json:"id"`
		} `json:"actions"`
	}
	if err := json.Unmarshal(response.Data, &plans); err != nil {
		t.Fatalf("unmarshal remediation plans: %v", err)
	}
	if len(plans) == 0 || len(plans[0].Actions) == 0 {
		t.Fatalf("expected at least one remediation action")
	}
	return plans[0].Actions[0].ID
}

func waitForWorkflowStatus(t *testing.T, router http.Handler, investigationID string, want string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		response := request(t, router, http.MethodGet, "/api/v1/investigations/"+investigationID+"/run", nil)
		assertStatus(t, response, http.StatusOK)
		var data map[string]any
		if err := json.Unmarshal(response.Data, &data); err != nil {
			t.Fatalf("unmarshal run response: %v", err)
		}
		if got, _ := data["status"].(string); got == want {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("workflow did not reach status %q", want)
}

func assertEventStep(t *testing.T, response apiResponse, step string) {
	t.Helper()
	var events []struct {
		Step string `json:"step"`
	}
	if err := json.Unmarshal(response.Data, &events); err != nil {
		t.Fatalf("unmarshal events: %v", err)
	}
	for _, event := range events {
		if event.Step == step {
			return
		}
	}
	t.Fatalf("event step %q not found in %+v", step, events)
}
