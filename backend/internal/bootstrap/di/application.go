/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package di

import (
	"fmt"
	"strings"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/adapters/ai/common"
	ollamaadapter "github.com/Vineet0197/cloudpilot/internal/adapters/ai/ollama"
	openaiadapter "github.com/Vineet0197/cloudpilot/internal/adapters/ai/openai"
	planningadapter "github.com/Vineet0197/cloudpilot/internal/adapters/ai/planning"
	demo "github.com/Vineet0197/cloudpilot/internal/adapters/demo"
	authapp "github.com/Vineet0197/cloudpilot/internal/application/auth"
	incidentapp "github.com/Vineet0197/cloudpilot/internal/application/incident"
	investigationapp "github.com/Vineet0197/cloudpilot/internal/application/investigation"
	remediationapp "github.com/Vineet0197/cloudpilot/internal/application/remediation"
	reportapp "github.com/Vineet0197/cloudpilot/internal/application/report"
	serviceapp "github.com/Vineet0197/cloudpilot/internal/application/service"
	workflowapp "github.com/Vineet0197/cloudpilot/internal/application/workflow"
	"github.com/Vineet0197/cloudpilot/internal/bootstrap/logger"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/clock"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
	"go.uber.org/zap"
)

func (c *Container) buildApplication() error {
	systemClock := clock.SystemClock{}
	idGenerator := ids.UUIDGenerator{}

	authUseCase, err := authapp.NewService(authapp.Dependencies{
		Repository: c.Users,
		IDs:        idGenerator,
	})
	if err != nil {
		return err
	}
	incidentUseCase, err := incidentapp.NewService(incidentapp.Dependencies{
		Repository: c.Incidents,
		Clock:      systemClock,
		IDs:        idGenerator,
	})
	if err != nil {
		return err
	}
	ranker, planner, err := c.buildAIPlanningAdapters()
	if err != nil {
		return err
	}
	investigationUseCase, err := investigationapp.NewService(investigationapp.Dependencies{
		Incidents:      c.Incidents,
		Investigations: c.Investigations,
		Services:       c.Services,
		Packs:          c.Packs,
		Collectors:     c.buildEvidenceCollectors(),
		Ranker:         ranker,
		Clock:          systemClock,
		IDs:            idGenerator,
		Logger:         c.Logger.Named(logger.ComponentInvestigator),
	})
	if err != nil {
		return err
	}
	remediationUseCase, err := remediationapp.NewService(remediationapp.Dependencies{
		Incidents:      c.Incidents,
		Investigations: c.Investigations,
		Remediations:   c.Remediations,
		Services:       c.Services,
		Packs:          c.Packs,
		Policies:       c.Policies,
		Planner:        planner,
		Evaluator:      demo.NewPolicyEvaluator(),
		Executor:       demo.NewActionExecutor(),
		Clock:          systemClock,
		Logger:         c.Logger.Named(logger.ComponentRemediation),
	})
	if err != nil {
		return err
	}
	reportUseCase, err := reportapp.NewService(reportapp.Dependencies{
		Incidents:      c.Incidents,
		Investigations: c.Investigations,
		Remediations:   c.Remediations,
		Logger:         c.Logger.Named(logger.ComponentReviewer),
	})
	if err != nil {
		return err
	}
	serviceUseCase, err := serviceapp.NewService(serviceapp.Dependencies{
		Catalog: c.Services,
		Users:   c.Users,
	})
	if err != nil {
		return err
	}
	workflowUseCase, err := workflowapp.NewService(workflowapp.Dependencies{
		Runs:           c.WorkflowRuns,
		Events:         c.ProgressEvents,
		Investigations: investigationUseCase,
		Remediations:   remediationUseCase,
		Reports:        reportUseCase,
		Clock:          systemClock,
		IDs:            idGenerator,
		Logger:         c.Logger.Named(logger.ComponentWorkflow),
	})
	if err != nil {
		return err
	}

	c.AuthUseCase = authUseCase
	c.IncidentUseCase = incidentUseCase
	c.InvestigationUseCase = investigationUseCase
	c.RemediationUseCase = remediationUseCase
	c.ReportUseCase = reportUseCase
	c.WorkflowUseCase = workflowUseCase
	c.ServiceUseCase = serviceUseCase
	return nil
}

func (c *Container) buildAIPlanningAdapters() (outbound.HypothesisRanker, outbound.RemediationPlanner, error) {
	if !c.Config.Features.AIEnabled {
		if !c.Config.Adapters.Demo.Enabled {
			return nil, nil, fmt.Errorf("AI planning is disabled and demo planning adapters are disabled")
		}
		c.Logger.Named(logger.ComponentAI).Warn("AI disabled; using local non-production demo hypothesis and remediation adapters",
			zap.Bool("ai_enabled", c.Config.Features.AIEnabled),
			zap.Bool("demo_enabled", c.Config.Adapters.Demo.Enabled),
		)
		return demo.NewHypothesisRanker(), demo.NewRemediationPlanner(), nil
	}
	generator, err := c.buildJSONGenerator()
	if err != nil {
		return nil, nil, err
	}
	return planningadapter.NewHypothesisRanker(generator), planningadapter.NewRemediationPlanner(generator), nil
}

func (c *Container) buildJSONGenerator() (common.JSONGenerator, error) {
	provider := strings.ToLower(strings.TrimSpace(c.Config.AI.Provider))
	switch provider {
	case "openai":
		client, err := openaiadapter.NewClient(openaiadapter.ClientOptions{
			BaseURL:         c.Config.OpenAI.BaseURL,
			APIKey:          c.Config.OpenAI.APIKey,
			Model:           c.Config.OpenAI.Model,
			Timeout:         time.Duration(c.Config.OpenAI.TimeoutSeconds) * time.Second,
			MaxOutputTokens: c.Config.OpenAI.MaxOutputTokens,
		})
		if err != nil {
			return nil, err
		}
		c.Logger.Named(logger.ComponentAI).Info("AI JSON generator enabled",
			zap.String("provider", provider),
			zap.String("model", c.Config.OpenAI.Model),
			zap.String("base_url", c.Config.OpenAI.BaseURL),
		)
		return client, nil
	case "ollama":
		client, err := ollamaadapter.NewClient(ollamaadapter.ClientOptions{
			BaseURL:         c.Config.Ollama.BaseURL,
			Model:           c.Config.Ollama.Model,
			Timeout:         time.Duration(c.Config.Ollama.TimeoutSeconds) * time.Second,
			MaxOutputTokens: c.Config.Ollama.MaxOutputTokens,
		})
		if err != nil {
			return nil, err
		}
		c.Logger.Named(logger.ComponentAI).Info("AI JSON generator enabled",
			zap.String("provider", provider),
			zap.String("model", c.Config.Ollama.Model),
			zap.String("base_url", c.Config.Ollama.BaseURL),
		)
		return client, nil
	default:
		return nil, fmt.Errorf("unsupported AI provider %q", c.Config.AI.Provider)
	}
}
