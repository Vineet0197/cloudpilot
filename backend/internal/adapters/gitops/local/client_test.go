/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package local

import "testing"

func TestParseLogOutput(t *testing.T) {
	output := "abc123\x1fAlice\x1f2026-08-01T10:00:00Z\x1fUpdate checkout manifest\nmanifests/checkout-api/deployment.yaml\n\n"

	changes, err := parseLogOutput(output)
	if err != nil {
		t.Fatalf("parseLogOutput returned error: %v", err)
	}
	if len(changes) != 1 {
		t.Fatalf("len(changes) = %d, want 1", len(changes))
	}
	if changes[0].CommitHash != "abc123" {
		t.Fatalf("commit hash = %q, want abc123", changes[0].CommitHash)
	}
	if len(changes[0].Files) != 1 || changes[0].Files[0] != "manifests/checkout-api/deployment.yaml" {
		t.Fatalf("files = %#v, want checkout manifest", changes[0].Files)
	}
}
