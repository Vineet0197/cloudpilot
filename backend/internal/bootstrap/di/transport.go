/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package di

import (
	"github.com/Vineet0197/cloudpilot/internal/transport/http"
	transportHandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler"
	authhandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler/auth"
	"github.com/Vineet0197/cloudpilot/internal/transport/http/handler/health"
	incidenthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler/incident"
	investigationhandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler/investigation"
	remediationhandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler/remediation"
	reporthandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler/report"
	servicehandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler/service"
	workflowhandler "github.com/Vineet0197/cloudpilot/internal/transport/http/handler/workflow"
)

func (c *Container) buildTransport() error {
	handlers := []transportHandler.Registrar{
		health.NewHandler(c.Config),
		authhandler.NewHandler(c.AuthUseCase),
		incidenthandler.NewHandler(c.IncidentUseCase),
		investigationhandler.NewHandler(c.InvestigationUseCase),
		workflowhandler.NewHandler(c.WorkflowUseCase),
		remediationhandler.NewHandler(c.RemediationUseCase),
		reporthandler.NewHandler(c.ReportUseCase),
		servicehandler.NewHandler(c.ServiceUseCase),
	}

	router := http.NewRouter(c.Config, c.Logger, c.AuthUseCase, handlers)
	c.Server = http.NewServer(c.Config, c.Logger, router)
	return nil
}
