/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package validation

import "strings"

func CleanString(value string) string {
	return strings.TrimSpace(value)
}

func IsBlank(value string) bool {
	return CleanString(value) == ""
}

func CleanMap(source map[string]string) map[string]string {
	result := map[string]string{}
	for key, value := range source {
		key = CleanString(key)
		value = CleanString(value)
		if key != "" && value != "" {
			result[key] = value
		}
	}
	return result
}

func CloneMap(source map[string]string) map[string]string {
	result := make(map[string]string, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func CleanStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = CleanString(value)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

func UniqueStrings(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = CleanString(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
