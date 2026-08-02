/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package validation

import "testing"

func TestCleanStringAndIsBlank(t *testing.T) {
	if got := CleanString("  service-a  "); got != "service-a" {
		t.Fatalf("CleanString() = %q, want service-a", got)
	}
	if !IsBlank("  ") {
		t.Fatalf("IsBlank() = false, want true")
	}
}

func TestCleanMap(t *testing.T) {
	got := CleanMap(map[string]string{
		" app ": " checkout ",
		"":      "ignored",
		"team":  " ",
	})

	if len(got) != 1 || got["app"] != "checkout" {
		t.Fatalf("CleanMap() = %#v, want app=checkout", got)
	}
}

func TestUniqueStrings(t *testing.T) {
	got := UniqueStrings([]string{" pack-a ", "", "pack-b", "pack-a"})
	want := []string{"pack-a", "pack-b"}

	if len(got) != len(want) {
		t.Fatalf("len(UniqueStrings()) = %d, want %d", len(got), len(want))
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("UniqueStrings()[%d] = %q, want %q", index, got[index], want[index])
		}
	}
}
