/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package prometheus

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

var _ common.MetricClient = (*Client)(nil)

func NewClient(options common.HTTPClientOptions) *Client {
	return &Client{
		baseURL: strings.TrimRight(validation.CleanString(options.BaseURL), "/"),
		client:  common.HTTPClientOrDefault(options.Client),
	}
}

func (c *Client) Query(ctx context.Context, query string) (common.MetricResult, error) {
	query = validation.CleanString(query)
	if c.baseURL == "" {
		return common.MetricResult{}, fmt.Errorf("prometheus base URL is required")
	}
	if query == "" {
		return common.MetricResult{}, fmt.Errorf("prometheus query is required")
	}

	endpoint, err := url.Parse(c.baseURL + "/api/v1/query")
	if err != nil {
		return common.MetricResult{}, err
	}
	params := endpoint.Query()
	params.Set("query", query)
	endpoint.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return common.MetricResult{}, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return common.MetricResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return common.MetricResult{}, fmt.Errorf("prometheus query returned status %d", resp.StatusCode)
	}

	var payload queryResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return common.MetricResult{}, err
	}
	if payload.Status != "success" {
		return common.MetricResult{}, fmt.Errorf("prometheus query failed: %s", payload.Error)
	}

	result := common.MetricResult{Query: query, Series: make([]common.MetricSeries, 0, len(payload.Data.Result))}
	for _, item := range payload.Data.Result {
		value := ""
		if len(item.Value) >= 2 {
			value, _ = item.Value[1].(string)
		}
		result.Series = append(result.Series, common.MetricSeries{
			Labels: item.Metric,
			Value:  value,
		})
	}
	return result, nil
}

type queryResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	Data   struct {
		Result []struct {
			Metric map[string]string `json:"metric"`
			Value  []any             `json:"value"`
		} `json:"result"`
	} `json:"data"`
}
