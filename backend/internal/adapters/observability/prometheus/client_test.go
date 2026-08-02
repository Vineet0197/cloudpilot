/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package prometheus

import (
	"net/http"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/common"
	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/testutil"
)

func TestClientQueriesHTTPAPI(t *testing.T) {
	client := NewClient(common.HTTPClientOptions{
		BaseURL: "http://prometheus.example",
		Client: &http.Client{Transport: testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/api/v1/query" {
				t.Fatalf("path = %s, want /api/v1/query", r.URL.Path)
			}
			if r.URL.Query().Get("query") != "up" {
				t.Fatalf("query = %s, want up", r.URL.Query().Get("query"))
			}
			return testutil.JSONResponse(`{"status":"success","data":{"result":[{"metric":{"__name__":"up"},"value":[1,"1"]}]}}`), nil
		})},
	})

	result, err := client.Query(t.Context(), "up")
	if err != nil {
		t.Fatalf("Query returned error: %v", err)
	}
	if len(result.Series) != 1 || result.Series[0].Value != "1" {
		t.Fatalf("result = %#v, want one series value 1", result)
	}
}
