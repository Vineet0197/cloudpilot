/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package di

import (
	demo "github.com/Vineet0197/cloudpilot/internal/adapters/demo"
	"github.com/Vineet0197/cloudpilot/internal/adapters/evidence/composite"
	gitopsadapter "github.com/Vineet0197/cloudpilot/internal/adapters/gitops"
	gitopslocal "github.com/Vineet0197/cloudpilot/internal/adapters/gitops/local"
	kubernetesadapter "github.com/Vineet0197/cloudpilot/internal/adapters/kubernetes"
	observabilityadapter "github.com/Vineet0197/cloudpilot/internal/adapters/observability"
	observabilitycommon "github.com/Vineet0197/cloudpilot/internal/adapters/observability/common"
	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/loki"
	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/prometheus"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	"go.uber.org/zap"
	"time"
)

func (c *Container) buildEvidenceCollectors() []outbound.EvidenceCollector {
	collectors := []outbound.EvidenceCollector{}

	if c.Config.Adapters.Demo.Enabled {
		collectors = append(collectors, demo.NewEvidenceCollector())
		c.logEvidenceCollector("configured evidence collector", zap.String("collector", "demo"), zap.Bool("enabled", true))
	}
	if c.Config.Adapters.Kubernetes.Enabled || c.Config.Features.KubernetesEnabled {
		client := kubernetesadapter.NewKubectlClient(kubernetesadapter.ClientOptions{
			Binary:         c.Config.Kubernetes.KubectlBinary,
			KubeconfigPath: c.Config.Kubernetes.KubeConfigPath,
			ContextName:    c.Config.Kubernetes.Context,
		})
		collectors = append(collectors, kubernetesadapter.NewEvidenceCollector(client))
		c.logEvidenceCollector("configured evidence collector",
			zap.String("collector", "kubernetes"),
			zap.Bool("enabled", true),
			zap.String("namespace", c.Config.Kubernetes.Namespace),
			zap.String("context", c.Config.Kubernetes.Context),
		)
	}
	if c.Config.Adapters.Observability.Enabled {
		metricsClient := prometheus.NewClient(observabilitycommon.HTTPClientOptions{
			BaseURL: c.Config.Observability.Metrics.BaseURL,
		})
		logClient := loki.NewClient(observabilitycommon.HTTPClientOptions{
			BaseURL: c.Config.Observability.Logs.BaseURL,
		})
		collectors = append(collectors, observabilityadapter.NewEvidenceCollector(
			observabilityadapter.NewMetricReader(metricsClient),
			observabilityadapter.NewLogReader(logClient, c.Config.Observability.Logs.Limit),
		))
		c.logEvidenceCollector("configured evidence collector",
			zap.String("collector", "observability"),
			zap.Bool("enabled", true),
			zap.String("metrics_base_url", c.Config.Observability.Metrics.BaseURL),
			zap.String("logs_base_url", c.Config.Observability.Logs.BaseURL),
		)
	}
	if c.Config.Adapters.GitOps.Enabled {
		lookback, err := time.ParseDuration(c.Config.GitOps.Lookback)
		if err != nil {
			lookback = 24 * time.Hour
		}
		client := gitopslocal.NewGitClient(gitopslocal.GitClientOptions{
			Binary:          c.Config.GitOps.GitBinary,
			IncludeDiffStat: c.Config.GitOps.IncludeDiffStat,
		})
		reader := gitopslocal.NewReader(gitopslocal.ReaderOptions{
			Client:     client,
			RepoPath:   c.Config.GitOps.RepoPath,
			Lookback:   lookback,
			MaxCommits: c.Config.GitOps.MaxCommits,
			PathHints:  c.Config.GitOps.PathHints,
		})
		collectors = append(collectors, gitopsadapter.NewEvidenceCollector(reader))
		c.logEvidenceCollector("configured evidence collector",
			zap.String("collector", "gitops"),
			zap.Bool("enabled", true),
			zap.String("repo_path", c.Config.GitOps.RepoPath),
		)
	}

	if len(collectors) <= 1 {
		c.logEvidenceCollector("evidence collector registry ready", zap.Int("collector_count", len(collectors)))
		return collectors
	}
	c.logEvidenceCollector("evidence collector registry ready", zap.Int("collector_count", len(collectors)), zap.String("mode", "composite"))
	return []outbound.EvidenceCollector{composite.NewCollector(collectors...)}
}

func (c *Container) logEvidenceCollector(message string, fields ...zap.Field) {
	if c.Logger != nil {
		c.Logger.Named("investigator").Info(message, fields...)
	}
}
