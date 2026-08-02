/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package loki

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/common"
	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

type Client struct {
	baseURL string
	client  *http.Client
}

var _ common.LogClient = (*Client)(nil)

func NewClient(options common.HTTPClientOptions) *Client {
	return &Client{
		baseURL: strings.TrimRight(validation.CleanString(options.BaseURL), "/"),
		client:  common.HTTPClientOrDefault(options.Client),
	}
}

func (c *Client) Query(ctx context.Context, query string, limit int) (common.LogResult, error) {
	query = validation.CleanString(query)
	if c.baseURL == "" {
		return common.LogResult{}, fmt.Errorf("loki base URL is required")
	}
	if query == "" {
		return common.LogResult{}, fmt.Errorf("loki query is required")
	}
	if limit <= 0 {
		limit = 100
	}

	endpoint, err := url.Parse(c.baseURL + "/loki/api/v1/query_range")
	if err != nil {
		return common.LogResult{}, err
	}
	params := endpoint.Query()
	params.Set("query", query)
	params.Set("limit", fmt.Sprintf("%d", limit))
	endpoint.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return common.LogResult{}, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return common.LogResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return common.LogResult{}, fmt.Errorf("loki query returned status %d", resp.StatusCode)
	}

	var payload queryRangeResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return common.LogResult{}, err
	}
	if payload.Status != "success" {
		return common.LogResult{}, fmt.Errorf("loki query failed")
	}

	result := common.LogResult{Query: query}
	for _, stream := range payload.Data.Result {
		for _, value := range stream.Values {
			if len(value) < 2 {
				continue
			}
			result.Entries = append(result.Entries, common.LogEntry{
				Labels:    stream.Stream,
				Timestamp: value[0],
				Line:      value[1],
			})
		}
	}
	return result, nil
}

type queryRangeResponse struct {
	Status string `json:"status"`
	Data   struct {
		Result []struct {
			Stream map[string]string `json:"stream"`
			Values [][]string        `json:"values"`
		} `json:"result"`
	} `json:"data"`
}
