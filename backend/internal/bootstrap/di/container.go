/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package di

import (
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/config"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	httpserver "github.com/Vineet0197/cloudpilot/internal/transport/http"
)

type Container struct {
	Config  *config.Config
	Logger  logger.Logger
	closers []func() error

	Incidents      outbound.IncidentRepository
	Investigations outbound.InvestigationRepository
	Remediations   outbound.RemediationRepository
	WorkflowRuns   outbound.WorkflowRunRepository
	ProgressEvents outbound.ProgressEventRepository
	Users          outbound.UserRepository
	Services       outbound.ServiceCatalog
	Packs          outbound.PackRegistry
	Policies       outbound.PolicyRepository

	IncidentUseCase      inbound.IncidentUseCase
	InvestigationUseCase inbound.InvestigationUseCase
	RemediationUseCase   inbound.RemediationUseCase
	ReportUseCase        inbound.ReportUseCase
	WorkflowUseCase      inbound.WorkflowUseCase
	AuthUseCase          inbound.AuthUseCase
	ServiceUseCase       inbound.ServiceUseCase

	Server *httpserver.Server
}

func NewContainer(cfg *config.Config, log logger.Logger) (*Container, error) {

	container := &Container{
		Config: cfg,
		Logger: log,
	}

	if err := container.build(); err != nil {
		return nil, err
	}

	return container, nil
}

func (c *Container) build() error {

	if err := c.buildInfrastructure(); err != nil {
		return err
	}

	if err := c.buildApplication(); err != nil {
		return err
	}

	if err := c.buildTransport(); err != nil {
		return err
	}

	return nil
}

func (c *Container) Close() error {
	var first error
	for _, closeFn := range c.closers {
		if err := closeFn(); err != nil && first == nil {
			first = err
		}
	}
	return first
}
