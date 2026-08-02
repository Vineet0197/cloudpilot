package ollama

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/adapters/ai/common"
)

func TestClientGenerateJSONUsesChatAPI(t *testing.T) {
	client, err := NewClient(ClientOptions{
		HTTPClient: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path != "/api/chat" {
				t.Fatalf("path = %s, want /api/chat", req.URL.Path)
			}
			var request map[string]any
			if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if request["model"] != "llama-test" {
				t.Fatalf("model = %v, want llama-test", request["model"])
			}
			if request["stream"] != false {
				t.Fatalf("stream = %v, want false", request["stream"])
			}
			if request["format"] == nil {
				t.Fatalf("request missing format: %+v", request)
			}
			body := `{"message":{"role":"assistant","content":"{\"items\":[\"ok\"]}"}}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
			}, nil
		})},
		BaseURL: "http://ollama.test",
		Model:   "llama-test",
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
