/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package registry

import (
	"os"
	"path/filepath"
	"sort"

	"go.yaml.in/yaml/v3"
)

func readYAMLFile[T any](path string, target *T) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, target)
}

func yamlFiles(paths ...string) ([]string, error) {
	result := []string{}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			result = append(result, path)
			continue
		}
		matches, err := filepath.Glob(filepath.Join(path, "*.yaml"))
		if err != nil {
			return nil, err
		}
		result = append(result, matches...)
	}
	sort.Strings(result)
	return result, nil
}
