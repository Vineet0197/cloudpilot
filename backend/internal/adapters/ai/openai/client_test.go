package openai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/adapters/ai/common"
)

func TestClientGenerateJSONUsesResponsesAPI(t *testing.T) {
	client, err := NewClient(ClientOptions{
		HTTPClient: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path != "/v1/responses" {
				t.Fatalf("path = %s, want /v1/responses", req.URL.Path)
			}
			if got := req.Header.Get("Authorization"); got != "Bearer test-key" {
				t.Fatalf("authorization header = %q", got)
			}
			var request map[string]any
			if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if request["model"] != "gpt-test" {
				t.Fatalf("model = %v, want gpt-test", request["model"])
			}
			text, ok := request["text"].(map[string]any)
			if !ok || text["format"] == nil {
				t.Fatalf("request missing text.format: %+v", request)
			}
			body := `{"output_text":"{\"items\":[\"ok\"]}"}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
			}, nil
		})},
		BaseURL: "https://api.openai.test/v1",
		APIKey:  "test-key",
		Model:   "gpt-test",
	})
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}

	var target struct {
		Items []string `json:"items"`
	}
	err = client.GenerateJSON(context.Background(), common.JSONRequest{
		Instructions: "return json",
		Input:        "input",
		Name:         "test_schema",
		Schema:       map[string]any{"type": "object"},
	}, &target)
	if err != nil {
		t.Fatalf("GenerateJSON returned error: %v", err)
	}
	if len(target.Items) != 1 || target.Items[0] != "ok" {
		t.Fatalf("items = %+v, want [ok]", target.Items)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
