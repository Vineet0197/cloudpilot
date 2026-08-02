/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package loki

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/common"
	"github.com/Vineet0197/cloudpilot/internal/adapters/observability/testutil"
)

func TestClientQueriesHTTPAPI(t *testing.T) {
	client := NewClient(common.HTTPClientOptions{
		BaseURL: "http://loki.example",
		Client: &http.Client{Transport: testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/loki/api/v1/query_range" {
				t.Fatalf("path = %s, want /loki/api/v1/query_range", r.URL.Path)
			}
			if !strings.Contains(r.URL.Query().Get("query"), "checkout-api") {
				t.Fatalf("query = %s, want checkout-api query", r.URL.Query().Get("query"))
			}
			if r.URL.Query().Get("limit") != "25" {
				t.Fatalf("limit = %s, want 25", r.URL.Query().Get("limit"))
			}
			return testutil.JSONResponse(`{"status":"success","data":{"result":[{"stream":{"service":"checkout-api"},"values":[["1","dependency error"]]}]}}`), nil
		})},
	})

	result, err := client.Query(t.Context(), `{service="checkout-api"} |= "error"`, 25)
	if err != nil {
		t.Fatalf("Query returned error: %v", err)
	}
	if len(result.Entries) != 1 || result.Entries[0].Line != "dependency error" {
		t.Fatalf("result = %#v, want one dependency error entry", result)
	}
}
