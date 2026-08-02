/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package ollama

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

var ErrInvalidConfig = errors.New("invalid Ollama adapter config")

type Client struct {
	httpClient      *http.Client
	baseURL         string
	model           string
	maxOutputTokens int
}

type ClientOptions struct {
	HTTPClient      *http.Client
	BaseURL         string
	Model           string
	Timeout         time.Duration
	MaxOutputTokens int
}

var _ common.JSONGenerator = (*Client)(nil)

func NewClient(options ClientOptions) (*Client, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(options.BaseURL), "/")
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	model := strings.TrimSpace(options.Model)
	if model == "" {
		return nil, fmt.Errorf("%w: model is required", ErrInvalidConfig)
	}
	timeout := options.Timeout
	if timeout <= 0 {
		timeout = 90 * time.Second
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
		model:           model,
		maxOutputTokens: maxOutputTokens,
	}, nil
}

func (c *Client) GenerateJSON(ctx context.Context, request common.JSONRequest, target any) error {
	payload := chatRequest{
		Model:  c.model,
		Stream: false,
		Messages: []message{
			{Role: "system", Content: request.Instructions + "\nReturn only valid JSON matching the supplied schema. Do not wrap JSON in markdown."},
			{Role: "user", Content: request.Input},
		},
		Format: request.Schema,
		Options: map[string]any{
			"num_predict": c.maxOutputTokens,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return err
	}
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
		return fmt.Errorf("ollama chat API returned %d: %s", resp.StatusCode, truncate(string(data), 800))
	}
	var parsed chatResponse
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("%w: decode Ollama response envelope: %w", common.ErrModelResponse, err)
	}
	content := extractJSON(strings.TrimSpace(parsed.Message.Content))
	if content == "" {
		return fmt.Errorf("%w: missing Ollama message content", common.ErrModelResponse)
	}
	if err := json.Unmarshal([]byte(content), target); err != nil {
		return fmt.Errorf("%w: decode Ollama structured JSON: %w: %s", common.ErrModelResponse, err, truncate(content, 800))
	}
	return nil
}

type chatRequest struct {
	Model    string         `json:"model"`
	Stream   bool           `json:"stream"`
	Messages []message      `json:"messages"`
	Format   map[string]any `json:"format,omitempty"`
	Options  map[string]any `json:"options,omitempty"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Message message `json:"message"`
}

func extractJSON(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "```json")
	value = strings.TrimPrefix(value, "```")
	value = strings.TrimSuffix(value, "```")
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "{") {
		return value
	}
	start := strings.Index(value, "{")
	end := strings.LastIndex(value, "}")
	if start >= 0 && end > start {
		return strings.TrimSpace(value[start : end+1])
	}
	return ""
}

func truncate(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "...[truncated]"
}
