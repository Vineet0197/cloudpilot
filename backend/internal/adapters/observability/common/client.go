/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package common

import (
	"context"
	"net/http"
	"time"
)

type MetricClient interface {
	Query(ctx context.Context, query string) (MetricResult, error)
}

type LogClient interface {
	Query(ctx context.Context, query string, limit int) (LogResult, error)
}

type MetricResult struct {
	Query  string
	Series []MetricSeries
}

type MetricSeries struct {
	Labels map[string]string
	Value  string
}

type LogResult struct {
	Query   string
	Entries []LogEntry
}

type LogEntry struct {
	Labels    map[string]string
	Timestamp string
	Line      string
}

type HTTPClientOptions struct {
	BaseURL string
	Client  *http.Client
}

func HTTPClientOrDefault(client *http.Client) *http.Client {
	if client != nil {
		return client
	}
	return &http.Client{Timeout: 10 * time.Second}
}
