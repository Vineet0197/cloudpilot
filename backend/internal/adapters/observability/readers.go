/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package observability

import (
	"context"
	"fmt"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/common"
	"github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	servicedomain "github.com/Vineet0197/cloudpilot/internal/domain/service"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type MetricReader struct {
	client common.MetricClient
}

var _ outbound.MetricReader = (*MetricReader)(nil)

func NewMetricReader(client common.MetricClient) *MetricReader {
	return &MetricReader{client: client}
}

func (r *MetricReader) QueryMetrics(ctx context.Context, profile *servicedomain.Profile, query string) ([]investigation.Evidence, error) {
	if profile == nil {
		return nil, fmt.Errorf("metric reader: service profile is required")
	}
	result, err := r.client.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	severity := investigation.SeverityInfo
	confidence := investigation.Confidence(0.6)
	if len(result.Series) > 0 {
		severity = investigation.SeverityWarning
		confidence = 0.78
	}

	item, err := investigation.NewEvidence(investigation.NewEvidenceParams{
		ID:         investigation.EvidenceID(fmt.Sprintf("ev-observability-metrics-%s", profile.ID())),
		Source:     "Metrics",
		Query:      result.Query,
		RawRef:     fmt.Sprintf("observability://metrics/%s", profile.ID()),
		Summary:    metricSummary(result),
		Severity:   severity,
		Confidence: confidence,
	})
	if err != nil {
		return nil, err
	}
	return []investigation.Evidence{item}, nil
}

type LogReader struct {
	client common.LogClient
	limit  int
}

var _ outbound.LogReader = (*LogReader)(nil)

func NewLogReader(client common.LogClient, limit int) *LogReader {
	return &LogReader{
		client: client,
		limit:  limit,
	}
}

func (r *LogReader) QueryLogs(ctx context.Context, profile *servicedomain.Profile, query string) ([]investigation.Evidence, error) {
	if profile == nil {
		return nil, fmt.Errorf("log reader: service profile is required")
	}
	result, err := r.client.Query(ctx, query, r.limit)
	if err != nil {
		return nil, err
	}

	severity := investigation.SeverityInfo
	confidence := investigation.Confidence(0.58)
	if len(result.Entries) > 0 {
		severity = investigation.SeverityWarning
		confidence = 0.76
	}

	item, err := investigation.NewEvidence(investigation.NewEvidenceParams{
		ID:         investigation.EvidenceID(fmt.Sprintf("ev-observability-logs-%s", profile.ID())),
		Source:     "Logs",
		Query:      result.Query,
		RawRef:     fmt.Sprintf("observability://logs/%s", profile.ID()),
		Summary:    logSummary(result),
		Severity:   severity,
		Confidence: confidence,
	})
	if err != nil {
		return nil, err
	}
	return []investigation.Evidence{item}, nil
}

func metricSummary(result common.MetricResult) string {
	if len(result.Series) == 0 {
		return "Metric query returned no active series."
	}
	parts := make([]string, 0, len(result.Series))
	for _, series := range result.Series {
		name := series.Labels["__name__"]
		if name == "" {
			name = "series"
		}
		parts = append(parts, fmt.Sprintf("%s=%s", name, series.Value))
	}
	return fmt.Sprintf("Metric query returned %d series: %s.", len(result.Series), strings.Join(parts, ", "))
}

func logSummary(result common.LogResult) string {
	if len(result.Entries) == 0 {
		return "Log query returned no matching entries."
	}
	samples := make([]string, 0, min(3, len(result.Entries)))
	for index, entry := range result.Entries {
		if index >= 3 {
			break
		}
		samples = append(samples, entry.Line)
	}
	return fmt.Sprintf("Log query returned %d entries. Samples: %s", len(result.Entries), strings.Join(samples, " | "))
}
