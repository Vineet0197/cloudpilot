/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/adapters/ai/common"
)

var (
	ErrMissingAPIKey = errors.New("missing OpenAI API key")
	ErrInvalidConfig = errors.New("invalid OpenAI adapter config")
)

type Client struct {
	httpClient      *http.Client
	baseURL         string
	apiKey          string
	model           string
	maxOutputTokens int
}

type ClientOptions struct {
	HTTPClient      *http.Client
	BaseURL         string
	APIKey          string
	Model           string
	Timeout         time.Duration
	MaxOutputTokens int
}

func NewClient(options ClientOptions) (*Client, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(options.BaseURL), "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	apiKey := strings.TrimSpace(options.APIKey)
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	model := strings.TrimSpace(options.Model)
	if model == "" {
		return nil, fmt.Errorf("%w: model is required", ErrInvalidConfig)
	}
	timeout := options.Timeout
	if timeout <= 0 {
		timeout = 45 * time.Second
	}
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}
	maxOutputTokens := options.MaxOutputTokens
	if maxOutputTokens <= 0 {
		maxOutputTokens = 2200
	}
	return &Client{
		httpClient:      httpClient,
		baseURL:         baseURL,
		apiKey:          apiKey,
		model:           model,
		maxOutputTokens: maxOutputTokens,
	}, nil
}

var _ common.JSONGenerator = (*Client)(nil)

func (c *Client) GenerateJSON(ctx context.Context, request common.JSONRequest, target any) error {
	payload := responseRequest{
		Model:           c.model,
		Instructions:    request.Instructions,
		Input:           request.Input,
		Text:            textConfig{Format: responseFormatFromRequest(request)},
		MaxOutputTokens: c.maxOutputTokens,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/responses", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("openai responses API returned %d: %s", resp.StatusCode, truncate(string(data), 800))
	}
	var parsed responsePayload
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("%w: decode OpenAI response envelope: %w", common.ErrModelResponse, err)
	}
	text := strings.TrimSpace(parsed.OutputText)
	if text == "" {
		text = extractOutputText(parsed.Output)
	}
	if text == "" {
		return fmt.Errorf("%w: missing OpenAI output_text", common.ErrModelResponse)
	}
	if err := json.Unmarshal([]byte(text), target); err != nil {
		return fmt.Errorf("%w: decode OpenAI structured JSON: %w: %s", common.ErrModelResponse, err, truncate(text, 800))
	}
	return nil
}

func responseFormatFromRequest(request common.JSONRequest) responseFormat {
	return responseFormat{
		Type:        "json_schema",
		Name:        request.Name,
		Description: request.Description,
		Strict:      true,
		Schema:      request.Schema,
	}
}

type responseRequest struct {
	Model           string     `json:"model"`
	Instructions    string     `json:"instructions"`
	Input           string     `json:"input"`
	Text            textConfig `json:"text"`
	MaxOutputTokens int        `json:"max_output_tokens,omitempty"`
}

type textConfig struct {
	Format responseFormat `json:"format"`
}

type responseFormat struct {
	Type        string         `json:"type"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Strict      bool           `json:"strict"`
	Schema      map[string]any `json:"schema"`
}

type responsePayload struct {
	OutputText string       `json:"output_text"`
	Output     []outputItem `json:"output"`
}

type outputItem struct {
	Content []contentItem `json:"content"`
}

type contentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func extractOutputText(items []outputItem) string {
	var builder strings.Builder
	for _, item := range items {
		for _, content := range item.Content {
			if content.Type == "output_text" || content.Type == "text" {
				builder.WriteString(content.Text)
			}
		}
	}
	return strings.TrimSpace(builder.String())
}

func truncate(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "...[truncated]"
}
